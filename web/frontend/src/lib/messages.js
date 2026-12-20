/** String lookup for React and imperative UI (dialogs, toasts and network errors). */
function lookup(resource, key) {
    let node = resource;
    for (const part of key.split('.')) {
        if (!node || typeof node !== 'object' || !Object.hasOwn(node, part)) return;
        node = node[part];
    }
    return node;
}

function message(resource, key) {
    const value = lookup(resource, key);
    if (typeof value === 'string') return value;
}

export function createTranslator(current, english, chinese) {
    const t = (key, vars, fallback) => {
        if (!key) return fallback ?? '';
        const path = String(key);
        const text = message(current, path) ?? message(english, path) ?? message(chinese, path) ?? fallback ?? path;
        if (!vars || typeof text !== 'string') return text;
        return text.replace(/\{\{\s*(\w+)\s*\}\}/g, (match, name) =>
            Object.hasOwn(vars, name) && vars[name] !== undefined ? String(vars[name]) : match);
    };
    // Older API records contain literal system messages in Chinese or English.
    // Only map exact values in a designated catalog section. Never replace parts
    // of arbitrary text.
    const indexes = new Map();
    const buildIndex = section => {
        const matches = new Map();
        for (const resource of [english, chinese, current]) {
            for (const [key, source] of Object.entries(lookup(resource, section) || {})) {
                if (typeof source !== 'string' || !source) continue;
                const keys = matches.get(source) || [];
                if (!keys.includes(key)) keys.push(key);
                matches.set(source, keys);
            }
        }
        return matches;
    };
    t.stored = (section, value, id) => {
        if (!value) return value;
        if (!indexes.has(section)) indexes.set(section, buildIndex(section));
        const keys = indexes.get(section).get(value) || [];
        const key = id === undefined
            ? keys[0]
            : keys.find(candidate => candidate === id || candidate.startsWith(id + ':'));
        if (!key) return value;
        return t(`${section}.${key}`, null, value);
    };
    return t;
}

// Outside React these functions read the most recently activated locale at call time.
let active = { lang: 'en-US', t: createTranslator() };
export function activateLocale(locale) {
    active = locale;
}
export function currentLanguage() {
    return active.lang;
}
export function translate(...args) {
    return active.t(...args);
}
