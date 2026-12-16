const units = ['B', 'KB', 'MB', 'GB', 'TB'];

export function formatBytes(bytes: number): string {
    let value = bytes;
    let unit = 0;
    while (value >= 1024 && unit < units.length - 1) {
        value /= 1024;
        unit++;
    }

    return `${value.toFixed(unit === 0 || value >= 100 ? 0 : 1)} ${units[unit]}`;
}

const numberFormat = new Intl.NumberFormat('en');

export function formatNumber(value: number): string {
    return numberFormat.format(value);
}

export function plural(count: number, noun: string): string {
    return `${formatNumber(count)} ${noun}${count === 1 ? '' : 's'}`;
}

export function basename(path: string): string {
    return path.split('/').filter(Boolean).pop() ?? path;
}

export function initials(title: string): string {
    return title
        .split(/\s+/)
        .filter(Boolean)
        .slice(0, 2)
        .map((word) => Array.from(word)[0]?.toUpperCase() ?? '')
        .join('');
}

export function inkOn(hex: string): 'text-black' | 'text-white' {
    const [red, green, blue] = [1, 3, 5].map((at) => {
        const channel = parseInt(hex.slice(at, at + 2), 16) / 255;

        return channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4;
    });

    // At luminance 0.179 black and white text contrast equally (4.58:1), so either side stays above 4.5:1.
    return 0.2126 * red + 0.7152 * green + 0.0722 * blue > 0.179 ? 'text-black' : 'text-white';
}

export function workLabel(work: { kind: string; number: number | null; title: string }): string {
    return work.title || (work.number === null ? work.kind : `${work.kind} ${work.number}`);
}
