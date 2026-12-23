export interface ParsedNaturalDate {
  dueAt: string | null; // ISO string, or null for standalone interval reminders
  repeatMinutes?: number; // >0 for standalone interval reminders (e.g. "每5分钟", "every 10m")
  matchedText: string;
  cleanTitle: string;
  displayLabel: string;
}

const WEEKDAY_MAP: Record<string, number> = {
  日: 0,
  天: 0,
  一: 1,
  二: 2,
  三: 3,
  四: 4,
  五: 5,
  六: 6,
};

function formatDisplay(d: Date, now: Date, locale: "zh" | "en" = "zh"): string {
  const hh = String(d.getHours()).padStart(2, "0");
  const mm = String(d.getMinutes()).padStart(2, "0");
  const startToday = new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime();
  const startTarget = new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();
  const diff = Math.round((startTarget - startToday) / 86_400_000);
  if (diff === 0) return `${locale === "en" ? "Today" : "今天"} ${hh}:${mm}`;
  if (diff === 1) return `${locale === "en" ? "Tomorrow" : "明天"} ${hh}:${mm}`;
  if (diff === 2 && locale === "zh") return `后天 ${hh}:${mm}`;
  const mo = String(d.getMonth() + 1).padStart(2, "0");
  const da = String(d.getDate()).padStart(2, "0");
  return `${mo}-${da} ${hh}:${mm}`;
}

function stripMatch(raw: string, match: RegExpMatchArray): string {
  const idx = match.index ?? 0;
  const before = raw.slice(0, idx);
  const after = raw.slice(idx + match[0].length);
  const combined = `${before} ${after}`.replace(/\s+/g, " ").trim();
  return combined || raw.trim();
}

function parseOptionalTime(
  period: string | undefined,
  hourRaw: string | undefined,
  minRaw: string | undefined,
  halfFlag: string | undefined,
  defaultHour: number,
  defaultMin = 0,
): { hour: number; min: number } {
  let hour = defaultHour;
  let min = defaultMin;
  if (hourRaw !== undefined && hourRaw !== "") {
    hour = Number(hourRaw);
    min = halfFlag === "半" ? 30 : minRaw ? Number(minRaw) : 0;
    if (
      (period === "下午" || period === "晚上" || period === "今晚" || period === "明晚" || period === "pm" || period === "PM") &&
      hour >= 1 &&
      hour <= 11
    ) {
      hour += 12;
    }
    if ((period === "中午") && hour >= 1 && hour <= 5) {
      hour += 12;
    }
  } else if (period) {
    if (period.includes("早") || period === "上午") {
      hour = 9;
    } else if (period === "中午") {
      hour = 12;
    } else if (period === "下午") {
      hour = 14;
    } else if (period.includes("晚")) {
      hour = 20;
    }
  }
  hour = Math.max(0, Math.min(23, hour));
  min = Math.max(0, Math.min(59, min));
  return { hour, min };
}

/**
 * Extracts a natural-language due date/time from a Chinese or English task string.
 * Examples:
 * - "30分钟后 开会"
 * - "2小时后 检查构建"
 * - "明天 9:30 提交周报"
 * - "今晚8点半 健身"
 * - "下周一 10点 评审"
 * - "12月25日 14:00 发布"
 * - "tomorrow 5pm send report"
 * - "in 45m check oven"
 */
export function parseNaturalDate(
  input: string,
  now = new Date(),
  locale: "zh" | "en" = "zh",
): ParsedNaturalDate | null {
  const raw = input.trim();
  if (raw.length < 2) return null;

  // 0a. Standalone interval in Chinese: "每5分钟 喝水" / "每隔半小时 远眺" / "每1小时 活动"
  const intZh = raw.match(/每(?:隔)?\s*(?:(\d+(?:\.\d+)?)\s*(?:分钟|分|小时|时)|半小时)/);
  if (intZh) {
    let mins = 30;
    if (!intZh[0].includes("半小时")) {
      const val = parseFloat(intZh[1]);
      const isHours = intZh[0].includes("小时") || intZh[0].includes("时");
      mins = Math.round(isHours ? val * 60 : val);
    }
    if (mins >= 1) {
      const clamped = Math.min(1440, mins);
      const displayLabel =
        locale === "en" ? `Every ${clamped}m` : `每 ${clamped} 分钟`;
      return {
        dueAt: null,
        repeatMinutes: clamped,
        matchedText: intZh[0],
        cleanTitle: stripMatch(raw, intZh),
        displayLabel,
      };
    }
  }

  // 0b. Standalone interval in English: "every 5m drink water" / "every 2 hours stretch"
  const intEn = raw.match(
    /\bevery\s+(\d+(?:\.\d+)?)\s*(m|min|mins|minute|minutes|h|hr|hrs|hour|hours)\b/i,
  );
  if (intEn) {
    const val = parseFloat(intEn[1]);
    const unit = intEn[2].toLowerCase();
    const mins = unit.startsWith("h") ? Math.round(val * 60) : Math.round(val);
    if (mins >= 1) {
      const clamped = Math.min(1440, mins);
      const displayLabel =
        locale === "en" ? `Every ${clamped}m` : `每 ${clamped} 分钟`;
      return {
        dueAt: null,
        repeatMinutes: clamped,
        matchedText: intEn[0],
        cleanTitle: stripMatch(raw, intEn),
        displayLabel,
      };
    }
  }

  // 1. Relative Chinese duration: "30分钟后" / "半小时后" / "2小时后"
  const relZh = raw.match(/(?:(\d+(?:\.\d+)?)\s*(?:分钟|分|小时|时)|半小时)(?:之)?后/);
  if (relZh) {
    const target = new Date(now.getTime());
    if (relZh[0].startsWith("半小时")) {
      target.setMinutes(target.getMinutes() + 30);
    } else {
      const val = parseFloat(relZh[1]);
      const isHours = relZh[0].includes("小时") || relZh[0].includes("时");
      target.setMinutes(target.getMinutes() + Math.round(isHours ? val * 60 : val));
    }
    target.setSeconds(0, 0);
    return {
      dueAt: target.toISOString(),
      matchedText: relZh[0],
      cleanTitle: stripMatch(raw, relZh),
      displayLabel: formatDisplay(target, now, locale),
    };
  }

  // 2. Relative English duration: "in 30m" / "in 2 hours"
  const relEn = raw.match(/\bin\s+(\d+(?:\.\d+)?)\s*(m|min|mins|minute|minutes|h|hr|hrs|hour|hours)\b/i);
  if (relEn) {
    const val = parseFloat(relEn[1]);
    const unit = relEn[2].toLowerCase();
    const mins = unit.startsWith("h") ? Math.round(val * 60) : Math.round(val);
    const target = new Date(now.getTime() + mins * 60_000);
    target.setSeconds(0, 0);
    return {
      dueAt: target.toISOString(),
      matchedText: relEn[0],
      cleanTitle: stripMatch(raw, relEn),
      displayLabel: formatDisplay(target, now, locale),
    };
  }

  // 3. Chinese relative days: 今天 / 今晚 / 今早 / 明天 / 明早 / 明晚 / 后天 / 大后天
  const dayZh = raw.match(
    /(今天|今晚|今早|明天|明早|明晚|后天|大后天)\s*(?:(上午|中午|下午|晚上|早上)?\s*(\d{1,2})(?:[点时](半)|[:：点时](\d{1,2})?))?/,
  );
  if (dayZh) {
    const token = dayZh[1];
    let offset = 0;
    let defaultHour = 18;
    if (token === "今晚") defaultHour = 20;
    else if (token === "今早") defaultHour = 9;
    else if (token === "明天") {
      offset = 1;
      defaultHour = 9;
    } else if (token === "明早") {
      offset = 1;
      defaultHour = 9;
    } else if (token === "明晚") {
      offset = 1;
      defaultHour = 20;
    } else if (token === "后天") {
      offset = 2;
      defaultHour = 9;
    } else if (token === "大后天") {
      offset = 3;
      defaultHour = 9;
    }
    const period = dayZh[2] ?? (token.includes("晚") ? "晚上" : token.includes("早") ? "早上" : undefined);
    const { hour, min } = parseOptionalTime(period, dayZh[3], dayZh[5], dayZh[4], defaultHour);
    const target = new Date(now.getFullYear(), now.getMonth(), now.getDate() + offset, hour, min, 0, 0);
    return {
      dueAt: target.toISOString(),
      matchedText: dayZh[0],
      cleanTitle: stripMatch(raw, dayZh),
      displayLabel: formatDisplay(target, now, locale),
    };
  }

  // 4. Chinese weekday: (下周|本周|这周|周|星期)[一二三四五六日天] + optional time
  const weekZh = raw.match(
    /(下周|本周|这周|周|星期)([一二三四五六日天])\s*(?:(上午|中午|下午|晚上|早上)?\s*(\d{1,2})(?:[点时](半)|[:：点时](\d{1,2})?))?/,
  );
  if (weekZh) {
    const prefix = weekZh[1];
    const targetDow = WEEKDAY_MAP[weekZh[2]];
    const curDow = now.getDay();
    let diff = (targetDow - curDow + 7) % 7;
    if (prefix === "下周") {
      // Next week's target day (Monday-based week)
      const curMonIdx = (curDow + 6) % 7;
      const targetMonIdx = (targetDow + 6) % 7;
      diff = 7 - curMonIdx + targetMonIdx;
    } else if (diff === 0 && (prefix === "周" || prefix === "星期")) {
      diff = 7;
    }
    const { hour, min } = parseOptionalTime(weekZh[3], weekZh[4], weekZh[6], weekZh[5], 9);
    const target = new Date(now.getFullYear(), now.getMonth(), now.getDate() + diff, hour, min, 0, 0);
    return {
      dueAt: target.toISOString(),
      matchedText: weekZh[0],
      cleanTitle: stripMatch(raw, weekZh),
      displayLabel: formatDisplay(target, now, locale),
    };
  }

  // 5. Explicit date: "12月25日 14:30" or "12-25 14:00" or "12/25"
  const dateExplicit = raw.match(
    /(?:(\d{1,2})月(\d{1,2})[日号]?|(?<![\d-])(\d{1,2})[-/](\d{1,2})(?![\d-/]))\s*(?:(上午|中午|下午|晚上|早上)?\s*(\d{1,2})(?:[点时](半)|[:：点时](\d{1,2})?))?/,
  );
  if (dateExplicit) {
    const month = Number(dateExplicit[1] ?? dateExplicit[3]);
    const day = Number(dateExplicit[2] ?? dateExplicit[4]);
    if (month >= 1 && month <= 12 && day >= 1 && day <= 31) {
      const { hour, min } = parseOptionalTime(
        dateExplicit[5],
        dateExplicit[6],
        dateExplicit[8],
        dateExplicit[7],
        9,
      );
      let year = now.getFullYear();
      let target = new Date(year, month - 1, day, hour, min, 0, 0);
      if (target.getTime() < now.getTime() - 86_400_000) {
        target = new Date(year + 1, month - 1, day, hour, min, 0, 0);
      }
      return {
        dueAt: target.toISOString(),
        matchedText: dateExplicit[0],
        cleanTitle: stripMatch(raw, dateExplicit),
        displayLabel: formatDisplay(target, now, locale),
      };
    }
  }

  // 6. English "tomorrow 5pm" / "today 14:30"
  const dayEn = raw.match(/\b(today|tomorrow)\b(?:\s+(\d{1,2})(?::(\d{2}))?\s*(am|pm)?)?/i);
  if (dayEn) {
    const offset = dayEn[1].toLowerCase() === "tomorrow" ? 1 : 0;
    const { hour, min } = parseOptionalTime(dayEn[4], dayEn[2], dayEn[3], undefined, offset ? 9 : 18);
    const target = new Date(now.getFullYear(), now.getMonth(), now.getDate() + offset, hour, min, 0, 0);
    return {
      dueAt: target.toISOString(),
      matchedText: dayEn[0],
      cleanTitle: stripMatch(raw, dayEn),
      displayLabel: formatDisplay(target, now, locale),
    };
  }

  // 7. Standalone time: "下午3点半 开会" / "18:30 买菜"
  const timeOnly = raw.match(
    /(上午|中午|下午|晚上|早上)\s*(\d{1,2})(?:[点时](半)|[:：点时](\d{1,2})?)|\b([01]?\d|2[0-3]):([0-5]\d)\b/,
  );
  if (timeOnly) {
    let hour = 9;
    let min = 0;
    if (timeOnly[5] !== undefined) {
      hour = Number(timeOnly[5]);
      min = Number(timeOnly[6]);
    } else {
      const parsed = parseOptionalTime(timeOnly[1], timeOnly[2], timeOnly[4], timeOnly[3], 9);
      hour = parsed.hour;
      min = parsed.min;
    }
    const target = new Date(now.getFullYear(), now.getMonth(), now.getDate(), hour, min, 0, 0);
    if (target.getTime() <= now.getTime()) {
      target.setDate(target.getDate() + 1);
    }
    return {
      dueAt: target.toISOString(),
      matchedText: timeOnly[0],
      cleanTitle: stripMatch(raw, timeOnly),
      displayLabel: formatDisplay(target, now, locale),
    };
  }

  return null;
}

/**
 * Splits pasted multi-line text into clean todo titles, stripping common Markdown/bullet prefixes.
 */
export function parseMultiLinePaste(text: string): string[] {
  const normalized = text.replace(/\r\n/g, "\n").replace(/\r/g, "\n");
  if (!normalized.includes("\n")) return [];

  const lines = normalized
    .split("\n")
    .map((line) =>
      line
        .trim()
        .replace(/^[-*•·]\s*\[[ xX]\]\s*/, "")
        .replace(/^\[[ xX]\]\s*/, "")
        .replace(/^[-*•·]\s+/, "")
        .replace(/^\d+[.)、]\s*/, "")
        .trim(),
    )
    .filter((line) => line.length > 0);

  return lines.length >= 2 ? lines : [];
}
