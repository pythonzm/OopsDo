import fs from "fs";
import path from "path";
import ts from "./node_modules/typescript/lib/typescript.js";

const src = fs.readFileSync(path.resolve("src/lib/naturalDate.ts"), "utf8");
const js = ts.transpileModule(src, {
  compilerOptions: { module: ts.ModuleKind.ESNext, target: ts.ScriptTarget.ES2022 },
}).outputText;
const mod = await import("data:text/javascript;base64," + Buffer.from(js).toString("base64"));

const base = new Date(2026, 11, 18, 10, 0, 0);
const cases = [
  ["30分钟后 开会", "开会", "今天 10:30"],
  ["明天 9:30 提交周报", "提交周报", "明天 09:30"],
  ["今晚8点半 健身", "健身", "今天 20:30"],
  ["下周一 10点 评审", "评审", "12-21 10:00"],
  ["下午3点半 对齐方案", "对齐方案", "今天 15:30"],
  ["tomorrow 5pm send report", "send report", "明天 17:00"],
  ["in 45m check build", "check build", "今天 10:45"],
  ["12月25日 14:00 发布", "发布", "12-25 14:00"],
];

for (const [input, wantTitle, wantLabel] of cases) {
  const r = mod.parseNaturalDate(input, base);
  if (!r || r.cleanTitle !== wantTitle || r.displayLabel !== wantLabel) {
    console.error("FAIL:", input, "got:", r, "want:", wantTitle, wantLabel);
    process.exit(1);
  }
  console.log("OK:", input, "=>", r.displayLabel, "|", r.cleanTitle);
}

const enRes = mod.parseNaturalDate("tomorrow 5pm send report", base, "en");
if (!enRes || enRes.cleanTitle !== "send report" || enRes.displayLabel !== "Tomorrow 17:00") {
  console.error("FAIL en locale:", enRes);
  process.exit(1);
}
console.log("OK (en):", enRes.displayLabel, "|", enRes.cleanTitle);

const lines = mod.parseMultiLinePaste("- [ ] 第一条\n2. 第二条\n• 第三条\n");
if (lines.length !== 3 || lines[0] !== "第一条" || lines[1] !== "第二条" || lines[2] !== "第三条") {
  console.error("FAIL multi-line:", lines);
  process.exit(1);
}
console.log("OK multi-line:", lines);
