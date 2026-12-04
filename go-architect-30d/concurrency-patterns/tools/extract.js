// 把页面里带 data-file 的代码块（填空替换成标准答案）导出成 Go 文件，便于 go vet / go test 校验。
// 用法：node tools/extract.js <输出目录>
const fs = require('fs');
const path = require('path');

const root = path.join(__dirname, '..');
const out = process.argv[2] || path.join(root, 'code');
const re = /<script type="text\/x-go"([^>]*)>([\s\S]*?)<\/script>/g;
let n = 0;

for (const f of fs.readdirSync(root).filter(f => f.endsWith('.html'))) {
  const html = fs.readFileSync(path.join(root, f), 'utf8');
  let m;
  while ((m = re.exec(html))) {
    const attr = m[1].match(/data-file="([^"]+)"/);
    if (!attr) continue;
    let src = m[2].replace(/⟦([\s\S]*?)⟧/g, (_, a) => a.split('‖')[0]);
    src = src.replace(/^\s*\n/, '');
    const lines = src.split('\n');
    const min = Math.min(...lines.filter(l => l.trim()).map(l => l.match(/^[ \t]*/)[0].length));
    src = lines.map(l => l.slice(min)).join('\n').replace(/\s+$/, '') + '\n';
    const dst = path.join(out, attr[1]);
    fs.mkdirSync(path.dirname(dst), { recursive: true });
    fs.writeFileSync(dst, src);
    n++;
    console.log(f.padEnd(26), '->', attr[1]);
  }
}
console.log(`exported ${n} files to ${out}`);
