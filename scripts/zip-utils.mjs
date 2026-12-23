import zlib from 'node:zlib';

// Precomputed CRC32 table (IEEE 802.3)
const CRC_TABLE = new Uint32Array(256);
for (let i = 0; i < 256; i++) {
  let c = i;
  for (let k = 0; k < 8; k++) {
    c = (c & 1) ? (0xedb88320 ^ (c >>> 1)) : (c >>> 1);
  }
  CRC_TABLE[i] = c >>> 0;
}

export function crc32(buf) {
  let c = 0xffffffff;
  for (let i = 0; i < buf.length; i++) {
    c = CRC_TABLE[(c ^ buf[i]) & 0xff] ^ (c >>> 8);
  }
  return (c ^ 0xffffffff) >>> 0;
}

/**
 * Deterministic gzip (identical bytes across Windows, Linux, and macOS).
 */
export function deterministicGzip(buf) {
  const gz = Buffer.from(zlib.gzipSync(buf, { level: 9 }));
  // Normalize MTIME (bytes 4..7) = 0, XFL (byte 8) = 2, OS (byte 9) = 3 (Unix)
  gz.writeUInt32LE(0, 4);
  gz[8] = 2;
  gz[9] = 3;
  return gz;
}

/**
 * Parse a ZIP buffer into an ordered Map<entryName, { name, data, isDir, mode }>.
 */
export function readZip(buf) {
  let eocd = buf.length - 22;
  const minEocd = Math.max(0, buf.length - 65557);
  while (eocd >= minEocd && buf.readUInt32LE(eocd) !== 0x06054b50) {
    eocd--;
  }
  if (eocd < minEocd || buf.readUInt32LE(eocd) !== 0x06054b50) {
    throw new Error('Invalid ZIP file: EOCD signature not found');
  }

  const totalEntries = buf.readUInt16LE(eocd + 10);
  const cdOffset = buf.readUInt32LE(eocd + 16);
  const entries = new Map();

  let off = cdOffset;
  for (let i = 0; i < totalEntries; i++) {
    if (buf.readUInt32LE(off) !== 0x02014b50) {
      throw new Error(`Invalid ZIP central directory header at ${off}`);
    }
    const method = buf.readUInt16LE(off + 10);
    const compSize = buf.readUInt32LE(off + 20);
    const nameLen = buf.readUInt16LE(off + 28);
    const extraLen = buf.readUInt16LE(off + 30);
    const commentLen = buf.readUInt16LE(off + 32);
    const extAttr = buf.readUInt32LE(off + 38);
    const localOff = buf.readUInt32LE(off + 42);
    const name = buf.toString('utf8', off + 46, off + 46 + nameLen);

    const lNameLen = buf.readUInt16LE(localOff + 26);
    const lExtraLen = buf.readUInt16LE(localOff + 28);
    const dataStart = localOff + 30 + lNameLen + lExtraLen;
    const raw = buf.subarray(dataStart, dataStart + compSize);
    const isDir = name.endsWith('/');

    let data;
    if (isDir) {
      data = Buffer.alloc(0);
    } else if (method === 0) {
      data = Buffer.from(raw);
    } else if (method === 8) {
      data = zlib.inflateRawSync(raw);
    } else {
      throw new Error(`Unsupported ZIP compression method ${method} for ${name}`);
    }

    const unixMode = (extAttr >>> 16) & 0xffff;
    entries.set(name, {
      name,
      data,
      isDir,
      mode: unixMode || (isDir ? 0o040755 : 0o100644),
    });

    off += 46 + nameLen + extraLen + commentLen;
  }

  return entries;
}

/**
 * Write a deterministic UTF-8 ZIP archive with Unix permissions.
 * entries: Array<{ name: string, data: Buffer, isDir?: boolean, mode?: number }>
 */
export function writeZip(entries) {
  const localParts = [];
  const cdParts = [];
  let offset = 0;

  // Fixed DOS timestamp: 2026-12-23 00:00:00 for deterministic builds
  const dosTime = 0x0000;
  const dosDate = ((2026 - 1980) << 9) | (12 << 5) | 23;

  const sorted = [...entries].sort((a, b) => (a.name < b.name ? -1 : a.name > b.name ? 1 : 0));

  for (const entry of sorted) {
    const isDir = entry.isDir || entry.name.endsWith('/');
    const nameBuf = Buffer.from(entry.name, 'utf8');
    const data = isDir ? Buffer.alloc(0) : Buffer.from(entry.data);
    const crc = isDir ? 0 : crc32(data);

    let method = 0;
    let payload = data;
    if (!isDir && data.length > 0 && !entry.name.endsWith('.gz')) {
      const deflated = zlib.deflateRawSync(data, { level: 9 });
      if (deflated.length < data.length) {
        method = 8;
        payload = deflated;
      }
    }

    const flags = 0x0800; // UTF-8 filename flag
    const mode = entry.mode || (isDir ? 0o040755 : 0o100644);
    const extAttr = ((mode & 0xffff) << 16) | (isDir ? 0x10 : 0x00);

    // Local file header (30 bytes + name)
    const lfh = Buffer.alloc(30);
    lfh.writeUInt32LE(0x04034b50, 0);
    lfh.writeUInt16LE(20, 4); // version needed
    lfh.writeUInt16LE(flags, 6);
    lfh.writeUInt16LE(method, 8);
    lfh.writeUInt16LE(dosTime, 10);
    lfh.writeUInt16LE(dosDate, 12);
    lfh.writeUInt32LE(crc, 14);
    lfh.writeUInt32LE(payload.length, 18);
    lfh.writeUInt32LE(data.length, 22);
    lfh.writeUInt16LE(nameBuf.length, 26);
    lfh.writeUInt16LE(0, 28);

    localParts.push(lfh, nameBuf, payload);

    // Central directory header (46 bytes + name)
    const cdh = Buffer.alloc(46);
    cdh.writeUInt32LE(0x02014b50, 0);
    cdh.writeUInt16LE((3 << 8) | 20, 4); // version made by: Unix (3) + 2.0
    cdh.writeUInt16LE(20, 6);
    cdh.writeUInt16LE(flags, 8);
    cdh.writeUInt16LE(method, 10);
    cdh.writeUInt16LE(dosTime, 12);
    cdh.writeUInt16LE(dosDate, 14);
    cdh.writeUInt32LE(crc, 16);
    cdh.writeUInt32LE(payload.length, 20);
    cdh.writeUInt32LE(data.length, 24);
    cdh.writeUInt16LE(nameBuf.length, 28);
    cdh.writeUInt16LE(0, 30);
    cdh.writeUInt16LE(0, 32);
    cdh.writeUInt16LE(0, 34);
    cdh.writeUInt16LE(0, 36);
    cdh.writeUInt32LE(extAttr >>> 0, 38);
    cdh.writeUInt32LE(offset, 42);

    cdParts.push(cdh, nameBuf);
    offset += lfh.length + nameBuf.length + payload.length;
  }

  const cdBuf = Buffer.concat(cdParts);
  const eocd = Buffer.alloc(22);
  eocd.writeUInt32LE(0x06054b50, 0);
  eocd.writeUInt16LE(0, 4);
  eocd.writeUInt16LE(0, 6);
  eocd.writeUInt16LE(sorted.length, 8);
  eocd.writeUInt16LE(sorted.length, 10);
  eocd.writeUInt32LE(cdBuf.length, 12);
  eocd.writeUInt32LE(offset, 16);
  eocd.writeUInt16LE(0, 20);

  return Buffer.concat([...localParts, cdBuf, eocd]);
}

/**
 * Pure Node.js extractor for a single file inside a `.tar.gz` archive.
 * Supports standard POSIX/USTAR tar headers + GNU LongLink ('L') if present.
 */
export function extractFileFromTarGz(tarGzBuf, targetPath) {
  const tar = zlib.gunzipSync(tarGzBuf);
  let off = 0;
  let longName = '';

  while (off + 512 <= tar.length) {
    const hdr = tar.subarray(off, off + 512);
    if (hdr.every((b) => b === 0)) break;

    const rawName = hdr.subarray(0, 100).toString('utf8').replace(/\0.*$/, '');
    const prefix = hdr.subarray(345, 500).toString('utf8').replace(/\0.*$/, '');
    const sizeOct = hdr.subarray(124, 136).toString('ascii').replace(/\0.*$/, '').trim();
    const size = parseInt(sizeOct || '0', 8);
    const typeFlag = String.fromCharCode(hdr[156] || 48);

    const dataStart = off + 512;
    const dataEnd = dataStart + size;
    const entryName = longName || (prefix ? `${prefix}/${rawName}` : rawName);
    longName = '';

    if (typeFlag === 'L') {
      longName = tar.subarray(dataStart, dataEnd).toString('utf8').replace(/\0.*$/, '');
    } else if ((typeFlag === '0' || typeFlag === '\0') && (entryName === targetPath || entryName.endsWith(`/${targetPath}`))) {
      return Buffer.from(tar.subarray(dataStart, dataEnd));
    }

    off = dataStart + Math.ceil(size / 512) * 512;
  }

  throw new Error(`Entry "${targetPath}" not found in tar.gz archive`);
}
