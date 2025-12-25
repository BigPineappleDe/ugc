/**
 *
 * User: xuqing
 * Date: 00:04
 * Email: 544730126@qq.com
 * Blog: https://blog.fenglide.com.cn/
 * Project: web
 * Action:
 *
 */

export function sleep(second = 1) {
    return new Promise(resolve => setTimeout(resolve, second * 1000))
}

export function formatTimestamp(timestamp) {
    // 基本验证
    if (!timestamp || isNaN(timestamp)) {
        return '';
    }
    // 将秒级时间戳转换为毫秒级
    const date = new Date(timestamp * 1000);

    // 使用 Intl.DateTimeFormat 格式化
    const formatter = new Intl.DateTimeFormat('en-US', {
        month: 'short', // 更改为简写月份
        day: 'numeric',
        year: 'numeric',
        hour: 'numeric',
        minute: '2-digit',
        hour12: true,
        timeZone: 'America/New_York' // ET时区
    });

    const parts = formatter.formatToParts(date);
    const month = parts.find(part => part.type === 'month').value;
    const day = parts.find(part => part.type === 'day').value;
    const year = parts.find(part => part.type === 'year').value;
    const hour = parts.find(part => part.type === 'hour').value;
    const minute = parts.find(part => part.type === 'minute').value;
    const dayPeriod = parts.find(part => part.type === 'dayPeriod').value;

    // 注意：en-US 的 'short' 格式月份通常不带句点（如 Jan），但为了兼容旧格式，这里保留了末尾的句点。
    return `${month}. ${day}, ${year} ${hour}:${minute} ${dayPeriod.toLowerCase()} ET`;
}

export const formatTime = (timestamp) => {
    // Convert to milliseconds if it's a second-level timestamp
    const timestampInMs = timestamp?.toString().length === 10 ? timestamp * 1000 : timestamp;

    const now = new Date();
    const date = new Date(timestampInMs);

    // Calculate time difference (in milliseconds)
    const diff = now - date;
    const diffSeconds = Math.floor(diff / 1000);
    const diffMinutes = Math.floor(diff / (1000 * 60));
    const diffHours = Math.floor(diff / (1000 * 60 * 60));
    const diffDays = Math.floor(diff / (1000 * 60 * 60 * 24));

    // --- 1. Less than 1 minute (Just Now) ---
    if (diffSeconds < 60) {
        return "just now";
    }

    // --- 2. Same Day (Minutes or Hours Ago) ---
    if (now.toDateString() === date.toDateString()) {
        if (diffHours >= 1) {
            return `${diffHours} hour${diffHours > 1 ? 's' : ''} ago`;
        } else {
            // Since we handled 'just now', minimum is 1 minute ago.
            return `${diffMinutes} minute${diffMinutes > 1 ? 's' : ''} ago`;
        }
    }

        // --- 3. Within 7 Days (Days Ago) ---
        // Note: If we reach this 'else', the dates are different.
        // If the elapsed millisecond difference is less than 24 hours (diffDays = 0),
    // it must mean it was 'yesterday' (1 day ago). We enforce a minimum of 1 day here.
    else if (diffDays < 7) {
        const daysToDisplay = Math.max(1, diffDays);
        return `${daysToDisplay} day${daysToDisplay > 1 ? 's' : ''} ago`;
    }

    // --- 4. More than 7 Days (Specific Date) ---
    else {
        // Use English format: Month Day, Year (with short month name)
        const options = { year: 'numeric', month: 'short', day: 'numeric' }; // 更改为简写月份
        return date.toLocaleDateString('en-US', options);
    }
};



export function formatYearMonthDay(timestamp) {
    // 基本验证
    if (!timestamp || isNaN(timestamp)) {
        return '';
    }
    // 将秒级时间戳转换为毫秒级
    const date = new Date(timestamp * 1000);

    const now = new Date();
    const isCurrentYear = date.getFullYear() === now.getFullYear();

    // 添加序数词后缀的辅助函数
    const getOrdinalSuffix = (day) => {
        if (day > 3 && day < 21) return 'th';
        switch (day % 10) {
            case 1: return 'st';
            case 2: return 'nd';
            case 3: return 'rd';
            default: return 'th';
        }
    };

    if (isCurrentYear) {
        // 当年只显示月日，格式如 Sep 15th
        const formatter = new Intl.DateTimeFormat('en-US', {
            month: 'short', // 更改为简写月份
            day: 'numeric'
        });
        const parts = formatter.formatToParts(date);
        const month = parts.find(part => part.type === 'month').value;
        const day = parseInt(parts.find(part => part.type === 'day').value);

        return `${month} ${day}${getOrdinalSuffix(day)}`;
    } else {
        // 非当年显示年月日，格式如 Sep 15th, 2023
        const formatter = new Intl.DateTimeFormat('en-US', {
            month: 'short', // 更改为简写月份
            day: 'numeric',
            year: 'numeric'
        });
        const parts = formatter.formatToParts(date);
        const month = parts.find(part => part.type === 'month').value;
        const day = parseInt(parts.find(part => part.type === 'day').value);
        const year = parts.find(part => part.type === 'year').value;

        return `${month} ${day}${getOrdinalSuffix(day)}, ${year}`;
    }
}

export function formatTimeOrDate(timestamp) {
    // 基本验证
    if (!timestamp || isNaN(timestamp)) {
        return '';
    }
    // 将秒级时间戳转换为毫秒级
    const date = new Date(timestamp * 1000);

    const now = new Date();

    // 判断是否为当天
    if (date.toDateString() === now.toDateString()) {
        // 当天显示时:分
        const hours = date.getHours().toString().padStart(2, '0');
        const minutes = date.getMinutes().toString().padStart(2, '0');
        return `${hours}:${minutes}`;
    }

    // 添加序数词后缀的辅助函数
    const getOrdinalSuffix = (day) => {
        if (day > 3 && day < 21) return 'th';
        switch (day % 10) {
            case 1: return 'st';
            case 2: return 'nd';
            case 3: return 'rd';
            default: return 'th';
        }
    };

    // 判断是否为当年
    if (date.getFullYear() === now.getFullYear()) {
        // 当年但非当天，显示月日 (如 Sep 15th)
        const formatter = new Intl.DateTimeFormat('en-US', {
            month: 'short', // 更改为简写月份
            day: 'numeric'
        });
        const parts = formatter.formatToParts(date);
        const month = parts.find(part => part.type === 'month').value;
        const day = parseInt(parts.find(part => part.type === 'day').value);

        return `${month} ${day}${getOrdinalSuffix(day)}`;
    }

    // 非当年显示年月日 (如 Sep 15th, 2023)
    const formatter = new Intl.DateTimeFormat('en-US', {
        month: 'short', // 更改为简写月份
        day: 'numeric',
        year: 'numeric'
    });
    const parts = formatter.formatToParts(date);
    const month = parts.find(part => part.type === 'month').value;
    const day = parseInt(parts.find(part => part.type === 'day').value);
    const year = parts.find(part => part.type === 'year').value;

    return `${month} ${day}${getOrdinalSuffix(day)}, ${year}`;
}

// 以下函数不涉及月份/日期名称，保持不变

export function formatYearMonthDayFromTimestamp(timestamp) {
    // 基本验证
    if (!timestamp || isNaN(timestamp)) {
        return '';
    }
    // 将秒级时间戳转换为毫秒级
    const date = new Date(timestamp * 1000);

    // 格式化为年月日格式: YYYY-MM-DD
    const year = date.getFullYear();
    const month = (date.getMonth() + 1).toString().padStart(2, '0');
    const day = date.getDate().toString().padStart(2, '0');

    return `${year}-${month}-${day}`;
}

export function formatTimestampWithTime(timestamp) {
    // 基本验证
    if (!timestamp || isNaN(timestamp)) {
        return '';
    }
    // 将秒级时间戳转换为毫秒级
    const date = new Date(timestamp * 1000);

    // 格式化为年月日时分秒格式: YYYY-MM-DD HH:mm:ss
    const year = date.getFullYear();
    const month = (date.getMonth() + 1).toString().padStart(2, '0');
    const day = date.getDate().toString().padStart(2, '0');
    const hours = date.getHours().toString().padStart(2, '0');
    const minutes = date.getMinutes().toString().padStart(2, '0');
    const seconds = date.getSeconds().toString().padStart(2, '0');

    return `${year}-${month}-${day} ${hours}:${minutes}:${seconds}`;
}

// 识别十六进制的颜色代码是不是深色
export function isDarkColor(hexColor) {
    // 移除可能存在的 # 前缀
    const hex = hexColor.replace('#', '');
    // 处理三种格式: RGB, ARGB, RRGGBB, AARRGGBB
    let r, g, b;
    if (hex.length === 3 || hex.length === 4) {
        // 简短格式 (#RGB 或 #ARGB)
        r = parseInt(hex[0] + hex[0], 16);
        g = parseInt(hex[1] + hex[1], 16);
        b = parseInt(hex[2] + hex[2], 16);
    } else if (hex.length === 6 || hex.length === 8) {
        // 完整格式 (#RRGGBB 或 #AARRGGBB)
        const startIndex = hex.length === 8 ? 2 : 0; // 跳过alpha通道
        r = parseInt(hex[startIndex] + hex[startIndex + 1], 16);
        g = parseInt(hex[startIndex + 2] + hex[startIndex + 3], 16);
        b = parseInt(hex[startIndex + 4] + hex[startIndex + 5], 16);
    } else {
        // 无效格式，默认返回浅色
        return false;
    }
    // 使用相对亮度公式计算亮度: (0.299*R + 0.587*G + 0.114*B)
    const luminance = (0.299 * r + 0.587 * g + 0.114 * b) / 255;
    // 通常阈值设为0.5，小于0.5认为是深色
    return luminance < 0.5;
}

// 十六进制的颜色转rgba
export function hexToRgba(hexColor, alpha = 1) {
    // 移除可能存在的 # 前缀
    const hex = hexColor.replace('#', '');
    // 验证透明度值
    if (alpha < 0) alpha = 0;
    if (alpha > 1) alpha = 1;
    let r, g, b;
    if (hex.length === 3) {
        // 简短格式 (#RGB)
        r = parseInt(hex[0] + hex[0], 16);
        g = parseInt(hex[1] + hex[1], 16);
        b = parseInt(hex[2] + hex[2], 16);
    } else if (hex.length === 6) {
        // 完整格式 (#RRGGBB)
        r = parseInt(hex[0] + hex[1], 16);
        g = parseInt(hex[2] + hex[3], 16);
        b = parseInt(hex[4] + hex[5], 16);
    } else {
        // 不支持的格式，返回默认值
        return 'rgba(0, 0, 0, 1)';
    }
    return `rgba(${r}, ${g}, ${b}, ${alpha})`;
}

// 获取十六进制颜色深一点的颜色
export function darkenHexColor(hexColor, factor = 0.2) {
    // 移除可能存在的 # 前缀
    const hex = hexColor.replace('#', '');
    // 验证变暗因子
    if (factor < 0) factor = 0;
    if (factor > 1) factor = 1;
    let r, g, b
    if (hex.length === 3) {
        // 简短格式 (#RGB)
        r = parseInt(hex[0] + hex[0], 16);
        g = parseInt(hex[1] + hex[1], 16);
        b = parseInt(hex[2] + hex[2], 16);
    } else if (hex.length === 6) {
        // 完整格式 (#RRGGBB)
        r = parseInt(hex[0] + hex[1], 16);
        g = parseInt(hex[2] + hex[3], 16);
        b = parseInt(hex[4] + hex[5], 16);
    } else {
        // 不支持的格式，返回原颜色
        return hexColor;
    }

    // 计算变暗后的RGB值
    const darken = (color) => Math.floor(color * (1 - factor));

    const darkenedR = darken(r);
    const darkenedG = darken(g);
    const darkenedB = darken(b);

    // 转换回十六进制并确保两位数
    const toHex = (num) => {
        const hex = num.toString(16);
        return hex.length === 1 ? '0' + hex : hex;
    };

    return `#${toHex(darkenedR)}${toHex(darkenedG)}${toHex(darkenedB)}`;
}

// 获取适合十六进制背景色的文字颜色
export function getTextColorForBackground(hexColor) {
    // 移除可能存在的 # 前缀
    const hex = hexColor.replace('#', '');

    let r, g, b;
    if (hex.length === 3) {
        // 简短格式 (#RGB)
        r = parseInt(hex[0] + hex[0], 16);
        g = parseInt(hex[1] + hex[1], 16);
        b = parseInt(hex[2] + hex[2], 16);
    } else if (hex.length === 6) {
        // 完整格式 (#RRGGBB)
        r = parseInt(hex[0] + hex[1], 16);
        g = parseInt(hex[2] + hex[3], 16);
        b = parseInt(hex[4] + hex[5], 16);
    } else {
        // 不支持的格式，返回默认黑色
        return '#000000';
    }

    // 使用相对亮度公式计算亮度: (0.299*R + 0.587*G + 0.114*B)
    const luminance = (0.299 * r + 0.587 * g + 0.114 * b) / 255;

    // 如果亮度大于0.7（相对较亮），使用黑色文字；否则使用白色文字
    // 对于浅白色或浅灰色背景，使用黑色文字
    return luminance > 0.7 ? '#000000' : '#FFFFFF';
}

