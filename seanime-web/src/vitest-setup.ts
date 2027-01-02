/**
 * Runs before each test file. Whether Node has `localStorage` and `sessionStorage` globals depends
 * on its version, so every test file gets its own empty in-memory ones instead.
 *
 * Defined directly rather than with `vi.stubGlobal`, so that `vi.unstubAllGlobals()` in a test
 * restores these and not whatever Node provides.
 */
function createMemoryStorage(): Storage {
    const items = new Map<string, string>()
    return {
        get length() {
            return items.size
        },
        key: index => [...items.keys()][index] ?? null,
        getItem: key => items.get(String(key)) ?? null,
        setItem: (key, value) => {
            items.set(String(key), String(value))
        },
        removeItem: key => {
            items.delete(String(key))
        },
        clear: () => items.clear(),
    }
}

for (const name of ["localStorage", "sessionStorage"]) {
    Object.defineProperty(globalThis, name, {
        value: createMemoryStorage(),
        configurable: true,
        enumerable: true,
        writable: true,
    })
}

export {}
