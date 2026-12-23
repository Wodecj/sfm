import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const ROOT = path.resolve(__dirname, '..');

/**
 * Extract the section for `version` (matching `## [v<version>] - <subtitle>`)
 * from CHANGELOG.md.
 */
export function extractChangelogSection(changelogText, version) {
  const escaped = version.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  const headerRe = new RegExp(`^## \\[v${escaped}\\](?:\\s*-\\s*(.+))?$`, 'm');
  const m = headerRe.exec(changelogText);
  if (!m) {
    throw new Error(`CHANGELOG.md missing section for version v${version}`);
  }
  const subtitle = (m[1] || '').trim();
  const bodyStart = m.index + m[0].length;
  const rest = changelogText.slice(bodyStart);
  const nextIdx = rest.search(/\n## \[/);
  const body = (nextIdx === -1 ? rest : rest.slice(0, nextIdx)).trim();
  if (!body) {
    throw new Error(`CHANGELOG.md section for v${version} is empty`);
  }
  return { subtitle, body };
}

export function renderReleaseNotes({ version, channel, subtitle, body, sha256Sums }) {
  const titleLine = subtitle ? `## SFM ${version} · ${subtitle}` : `## SFM ${version}${channel ? ` (${channel})` : ''}`;
  return `${titleLine}

### 更新内容

${body}

### Magisk / KernelSU / APatch 更新方式

- **方式一（Magisk / KSU / APatch 直接覆盖安装）**：下载下方 \`SFM-${version}.zip\`（不要下 Source code 压缩包）→ 模块 → 从本地安装 → 刷入后重启即可。增量更新会自动保留订阅、\`box.json\`、\`config.yaml\`、\`baseConfig.yaml\` 和已保存的背景。
  - 若已安装 \`v20261223.2\` 及以上版本，也可直接在模块列表中点击「更新」按钮一键在线升级。
- **方式二（Android 14/15 应用隔离导致找不到 Termux 依赖时）**：将 \`SFM-${version}.zip\` 放入 \`/sdcard/Download/\`，临时给 Termux 授权 Root，执行：
  \`\`\`sh
  su -c 'magisk --install-module /sdcard/Download/SFM-${version}.zip'
  \`\`\`
  安装完成后重启手机并关闭 Termux 临时 Root 授权。
- **仅更新管理面板（不含后端改动）**：下载 \`SFM-${version}.sh\` 到 \`/sdcard/Download/\`，在临时授权 Root 的 Termux 中执行 \`su -c 'sh /sdcard/Download/SFM-${version}.sh'\`（支持从原版/R1 及历代版本一步升级，支持 \`check\` / \`install\` / \`restore\`）。

### 文件列表与 SHA-256

\`\`\`text
${sha256Sums.trim()}
\`\`\`
`;
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const meta = JSON.parse(fs.readFileSync(path.join(ROOT, 'version.json'), 'utf8'));
  const changelog = fs.readFileSync(path.join(ROOT, 'CHANGELOG.md'), 'utf8');
  const { subtitle, body } = extractChangelogSection(changelog, meta.version);

  const sumsPath = path.join(ROOT, 'dist', 'SHA256SUMS.txt');
  const sha256Sums = fs.existsSync(sumsPath) ? fs.readFileSync(sumsPath, 'utf8') : '(pending build)';
  const notes = renderReleaseNotes({
    version: meta.version,
    channel: meta.channel,
    subtitle,
    body,
    sha256Sums,
  });

  if (process.argv.includes('--title-only')) {
    console.log(subtitle ? `SFM ${meta.version} · ${subtitle}` : `SFM ${meta.version}`);
  } else {
    const outArgIdx = process.argv.indexOf('--out');
    if (outArgIdx !== -1 && process.argv[outArgIdx + 1]) {
      fs.writeFileSync(path.resolve(ROOT, process.argv[outArgIdx + 1]), notes, 'utf8');
    } else {
      process.stdout.write(notes);
    }
  }
}
