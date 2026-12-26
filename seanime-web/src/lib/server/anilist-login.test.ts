import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { markAnilistLoginStarted, takeAnilistLoginStarted } from "./anilist-login"

describe("AniList login", () => {
    beforeEach(() => {
        const values = new Map<string, string>()
        vi.stubGlobal("localStorage", {
            getItem: (key: string) => values.get(key) ?? null,
            setItem: (key: string, value: string) => void values.set(key, value),
            removeItem: (key: string) => void values.delete(key),
        })
        vi.useFakeTimers()
    })

    afterEach(() => {
        vi.useRealTimers()
        vi.unstubAllGlobals()
    })

    it("does not accept a callback that was not asked for", () => {
        expect(takeAnilistLoginStarted()).toBe(false)
    })

    it("accepts one callback per login", () => {
        markAnilistLoginStarted()
        expect(takeAnilistLoginStarted()).toBe(true)
        expect(takeAnilistLoginStarted()).toBe(false)
    })

    it("forgets a login that took too long", () => {
        markAnilistLoginStarted()
        vi.advanceTimersByTime(16 * 60 * 1000)
        expect(takeAnilistLoginStarted()).toBe(false)
    })
})
