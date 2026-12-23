package main

import (
	"archive/zip"
	"encoding/binary"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf16"
)

// Pure-Go Android APK label reader (parses AndroidManifest.xml + resources.arsc directly).
// Eliminates the legacy Termux `aapt` dependency completely!

const (
	resStringPoolType = 0x0001
	resTableType      = 0x0002
	resXMLType        = 0x0003
	resXMLResourceMap = 0x0180
	resXMLStartElem   = 0x0102
	resTablePackage   = 0x0200
	resTableTypeType  = 0x0201

	attrLabelResID = 0x01010001 // android:label
	typeReference  = 0x01
	typeString     = 0x03
)

// ReadAPKLabel opens an APK file and extracts the human-readable application label
// (preferring zh-CN, then zh, then default) without invoking external `aapt`.
func ReadAPKLabel(apkPath string) string {
	zr, err := zip.OpenReader(apkPath)
	if err != nil {
		return ""
	}
	defer zr.Close()

	var manifestBytes, arscBytes []byte
	for _, f := range zr.File {
		switch f.Name {
		case "AndroidManifest.xml":
			manifestBytes = readZipEntry(f, 4*1024*1024)
		case "resources.arsc":
			arscBytes = readZipEntry(f, 32*1024*1024)
		}
	}
	if len(manifestBytes) == 0 {
		return ""
	}

	inlineStr, labelResID := parseManifestAppLabel(manifestBytes)
	if inlineStr != "" {
		return inlineStr
	}
	if labelResID != 0 && len(arscBytes) > 0 {
		return lookupARSCString(arscBytes, labelResID)
	}
	return ""
}

func readZipEntry(f *zip.File, maxBytes int64) []byte {
	rc, err := f.Open()
	if err != nil {
		return nil
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, maxBytes))
	if err != nil {
		return nil
	}
	return data
}

func parseStringPool(buf []byte) []string {
	if len(buf) < 28 {
		return nil
	}
	stringCount := int(binary.LittleEndian.Uint32(buf[8:12]))
	flags := binary.LittleEndian.Uint32(buf[16:20])
	stringsStart := int(binary.LittleEndian.Uint32(buf[20:24]))
	isUTF8 := (flags & (1 << 8)) != 0

	if stringCount <= 0 || stringCount > 500000 || 28+stringCount*4 > len(buf) || stringsStart >= len(buf) {
		return nil
	}

	out := make([]string, stringCount)
	for i := 0; i < stringCount; i++ {
		relOff := int(binary.LittleEndian.Uint32(buf[28+i*4 : 32+i*4]))
		pos := stringsStart + relOff
		if pos < 0 || pos >= len(buf) {
			continue
		}
		if isUTF8 {
			// Skip UTF-16 char length (1 or 2 bytes)
			if buf[pos]&0x80 != 0 {
				pos += 2
			} else {
				pos++
			}
			if pos >= len(buf) {
				continue
			}
			// Read UTF-8 byte length (1 or 2 bytes)
			var byteLen int
			if buf[pos]&0x80 != 0 {
				if pos+1 >= len(buf) {
					continue
				}
				byteLen = (int(buf[pos]&0x7f) << 8) | int(buf[pos+1])
				pos += 2
			} else {
				byteLen = int(buf[pos])
				pos++
			}
			if pos+byteLen <= len(buf) {
				out[i] = string(buf[pos : pos+byteLen])
			}
		} else {
			if pos+2 > len(buf) {
				continue
			}
			charLen := int(binary.LittleEndian.Uint16(buf[pos : pos+2]))
			pos += 2
			if charLen&0x8000 != 0 {
				if pos+2 > len(buf) {
					continue
				}
				charLen = ((charLen & 0x7fff) << 16) | int(binary.LittleEndian.Uint16(buf[pos:pos+2]))
				pos += 2
			}
			if pos+charLen*2 <= len(buf) {
				u16 := make([]uint16, charLen)
				for j := 0; j < charLen; j++ {
					u16[j] = binary.LittleEndian.Uint16(buf[pos+j*2 : pos+j*2+2])
				}
				out[i] = string(utf16.Decode(u16))
			}
		}
	}
	return out
}

func parseManifestAppLabel(buf []byte) (string, uint32) {
	if len(buf) < 8 || binary.LittleEndian.Uint16(buf[0:2]) != resXMLType {
		return "", 0
	}
	hdrSize := int(binary.LittleEndian.Uint16(buf[2:4]))
	pos := hdrSize
	var pool []string
	var resMap []uint32

	for pos+8 <= len(buf) {
		chunkType := binary.LittleEndian.Uint16(buf[pos : pos+2])
		chunkHdr := int(binary.LittleEndian.Uint16(buf[pos+2 : pos+4]))
		chunkSize := int(binary.LittleEndian.Uint32(buf[pos+4 : pos+8]))
		if chunkSize < 8 || pos+chunkSize > len(buf) {
			break
		}
		chunk := buf[pos : pos+chunkSize]
		switch chunkType {
		case resStringPoolType:
			pool = parseStringPool(chunk)
		case resXMLResourceMap:
			cnt := (chunkSize - chunkHdr) / 4
			resMap = make([]uint32, cnt)
			for i := 0; i < cnt; i++ {
				resMap[i] = binary.LittleEndian.Uint32(chunk[chunkHdr+i*4 : chunkHdr+i*4+4])
			}
		case resXMLStartElem:
			if len(chunk) >= chunkHdr+20 {
				nameIdx := int(binary.LittleEndian.Uint32(chunk[chunkHdr+4 : chunkHdr+8]))
				attrStart := int(binary.LittleEndian.Uint16(chunk[chunkHdr+8 : chunkHdr+10]))
				attrSize := int(binary.LittleEndian.Uint16(chunk[chunkHdr+10 : chunkHdr+12]))
				attrCount := int(binary.LittleEndian.Uint16(chunk[chunkHdr+12 : chunkHdr+14]))
				elemName := ""
				if nameIdx >= 0 && nameIdx < len(pool) {
					elemName = pool[nameIdx]
				}
				if elemName == "application" && attrSize >= 20 {
					base := chunkHdr + attrStart
					for i := 0; i < attrCount; i++ {
						aOff := base + i*attrSize
						if aOff+20 > len(chunk) {
							break
						}
						aNameIdx := int(binary.LittleEndian.Uint32(chunk[aOff+4 : aOff+8]))
						isLabel := false
						if aNameIdx >= 0 && aNameIdx < len(resMap) && resMap[aNameIdx] == attrLabelResID {
							isLabel = true
						} else if aNameIdx >= 0 && aNameIdx < len(pool) && pool[aNameIdx] == "label" {
							isLabel = true
						}
						if !isLabel {
							continue
						}
						valType := chunk[aOff+15]
						valData := binary.LittleEndian.Uint32(chunk[aOff+16 : aOff+20])
						if valType == typeString && int(valData) < len(pool) {
							return pool[valData], 0
						}
						if valType == typeReference {
							return "", valData
						}
					}
				}
			}
		}
		pos += chunkSize
	}
	return "", 0
}

func lookupARSCString(buf []byte, resID uint32) string {
	if len(buf) < 12 || binary.LittleEndian.Uint16(buf[0:2]) != resTableType {
		return ""
	}
	wantPkg := uint32((resID >> 24) & 0xff)
	wantType := uint8((resID >> 16) & 0xff)
	wantEntry := uint32(resID & 0xffff)

	hdrSize := int(binary.LittleEndian.Uint16(buf[2:4]))
	pos := hdrSize
	var globalPool []string

	bestScore := -1
	bestStr := ""

	for pos+8 <= len(buf) {
		chunkType := binary.LittleEndian.Uint16(buf[pos : pos+2])
		chunkHdr := int(binary.LittleEndian.Uint16(buf[pos+2 : pos+4]))
		chunkSize := int(binary.LittleEndian.Uint32(buf[pos+4 : pos+8]))
		if chunkSize < 8 || pos+chunkSize > len(buf) {
			break
		}
		chunk := buf[pos : pos+chunkSize]
		if chunkType == resStringPoolType && globalPool == nil {
			globalPool = parseStringPool(chunk)
		} else if chunkType == resTablePackage && len(chunk) >= chunkHdr {
			pkgID := binary.LittleEndian.Uint32(chunk[8:12])
			if pkgID == wantPkg {
				subPos := chunkHdr
				for subPos+8 <= len(chunk) {
					st := binary.LittleEndian.Uint16(chunk[subPos : subPos+2])
					sh := int(binary.LittleEndian.Uint16(chunk[subPos+2 : subPos+4]))
					ss := int(binary.LittleEndian.Uint32(chunk[subPos+4 : subPos+8]))
					if ss < 8 || subPos+ss > len(chunk) {
						break
					}
					if st == resTableTypeType && sh >= 24 && subPos+sh <= len(chunk) {
						tc := chunk[subPos : subPos+ss]
						typeID := tc[8]
						entryCount := binary.LittleEndian.Uint32(tc[12:16])
						entriesStart := int(binary.LittleEndian.Uint32(tc[16:20]))
						if typeID == wantType && wantEntry < entryCount {
							// Read ResTable_config language/country at offset 20 + 8 (lang[2], country[2])
							lang, country := "", ""
							if sh >= 32 {
								l0, l1 := tc[28], tc[29]
								c0, c1 := tc[30], tc[31]
								if l0 != 0 && l1 != 0 {
									lang = string([]byte{l0, l1})
								}
								if c0 != 0 && c1 != 0 {
									country = string([]byte{c0, c1})
								}
							}
							offPos := sh + int(wantEntry)*4
							if offPos+4 <= len(tc) {
								entryOff := binary.LittleEndian.Uint32(tc[offPos : offPos+4])
								if entryOff != 0xffffffff {
									ePos := entriesStart + int(entryOff)
									if ePos+16 <= len(tc) {
										eFlags := binary.LittleEndian.Uint16(tc[ePos+2 : ePos+4])
										if eFlags&0x0001 == 0 { // simple entry (not bag)
											valType := tc[ePos+11]
											valData := binary.LittleEndian.Uint32(tc[ePos+12 : ePos+16])
											if valType == typeString && int(valData) < len(globalPool) {
												s := globalPool[valData]
												score := 1
												if lang == "zh" && country == "CN" {
													score = 4
												} else if lang == "zh" {
													score = 3
												} else if lang == "" {
													score = 2
												}
												if score > bestScore && s != "" {
													bestScore = score
													bestStr = s
												}
											}
										}
									}
								}
							}
						}
					}
					subPos += ss
				}
			}
		}
		pos += chunkSize
	}
	return bestStr
}

type appLabelsFile struct {
	UpdateTime int64             `json:"updateTime"`
	Labels     map[string]string `json:"labels"`
}

func findPackageAPKs(pkg string) []string {
	out, err := exec.Command("dumpsys", "package", pkg).Output()
	if err != nil {
		return nil
	}
	seen := map[string]struct{}{}
	var apks []string
	add := func(p string) {
		p = strings.TrimSpace(p)
		if p == "" {
			return
		}
		if _, ok := seen[p]; !ok {
			seen[p] = struct{}{}
			apks = append(apks, p)
		}
	}
	for _, line := range strings.Split(string(out), "\n") {
		l := strings.TrimSpace(line)
		if strings.HasPrefix(l, "path:") {
			add(strings.TrimPrefix(l, "path:"))
		} else if strings.HasPrefix(l, "resourcePath=") {
			rp := strings.TrimSpace(strings.TrimPrefix(l, "resourcePath="))
			if rp == "" {
				continue
			}
			fi, err := os.Stat(rp)
			if err != nil {
				continue
			}
			if fi.IsDir() {
				if ents, err := os.ReadDir(rp); err == nil {
					for _, e := range ents {
						if strings.HasSuffix(e.Name(), ".apk") {
							add(filepath.Join(rp, e.Name()))
						}
					}
				}
			} else if strings.HasSuffix(rp, ".apk") {
				add(rp)
			} else {
				dir := filepath.Dir(rp)
				if ents, err := os.ReadDir(dir); err == nil {
					for _, e := range ents {
						if strings.HasSuffix(e.Name(), ".apk") {
							add(filepath.Join(dir, e.Name()))
						}
					}
				}
			}
		}
	}
	return apks
}

func resolvePackageLabel(pkg string) string {
	if pkg == "android" {
		return "系统框架"
	}
	for _, apk := range findPackageAPKs(pkg) {
		if lbl := ReadAPKLabel(apk); lbl != "" {
			return lbl
		}
	}
	return ""
}

func (a *App) RefreshAppLabelsOnce() error {
	fi, err := os.Stat("/data/system/packages.list")
	if err != nil {
		return err
	}
	mtime := fi.ModTime().UnixMilli()

	a.labelsMu.RLock()
	same := (mtime == a.labelsTime && len(a.labels) > 0)
	a.labelsMu.RUnlock()
	if same {
		return nil
	}

	raw, err := os.ReadFile("/data/system/packages.list")
	if err != nil {
		return err
	}
	pkgSet := map[string]struct{}{}
	var pkgs []string
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		p := fields[0]
		if _, ok := pkgSet[p]; !ok {
			pkgSet[p] = struct{}{}
			pkgs = append(pkgs, p)
		}
	}

	a.labelsMu.RLock()
	cur := make(map[string]string, len(a.labels))
	for k, v := range a.labels {
		if _, ok := pkgSet[k]; ok {
			cur[k] = v
		}
	}
	a.labelsMu.RUnlock()

	for _, p := range pkgs {
		if _, exists := cur[p]; !exists {
			cur[p] = resolvePackageLabel(p)
		}
	}

	a.labelsMu.Lock()
	a.labels = cur
	a.labelsTime = mtime
	a.labelsMu.Unlock()

	payload, _ := json.MarshalIndent(appLabelsFile{UpdateTime: mtime, Labels: cur}, "", "  ")
	return writeFileAtomic(a.pathAppLabels(), payload, 0o644)
}

func (a *App) StartAppLabelWatcher() {
	if a.platform != "android" {
		return
	}
	if data, err := os.ReadFile(a.pathAppLabels()); err == nil {
		var f appLabelsFile
		if json.Unmarshal(data, &f) == nil && f.Labels != nil {
			a.labelsMu.Lock()
			a.labels = f.Labels
			a.labelsTime = f.UpdateTime
			a.labelsMu.Unlock()
		}
	}
	go func() {
		_ = a.RefreshAppLabelsOnce()
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			_ = a.RefreshAppLabelsOnce()
		}
	}()
}
