import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { getPixelsFromLength } from "./css"

describe("getPixelsFromLength", () => {
    beforeEach(() => {
        vi.stubGlobal("window", { innerWidth: 1000, innerHeight: 500, document: { documentElement: { clientWidth: 1000, clientHeight: 500 } } })
        vi.spyOn(console, "error").mockImplementation(() => undefined)
    })
    afterEach(() => {
        vi.unstubAllGlobals()
        Reflect.deleteProperty(globalThis, "ranInTheApp")
        vi.restoreAllMocks()
    })

    it.each([
        ["320px", 320],
        ["50vw", 500],
        ["calc(50vw - 20px)", 480],
        ["calc(10px + 2 * 5px)", 20],
        ["calc((10px + 2px) * 3)", 36],
        ["calc(100px / 4 - -5px)", 30],
        ["calc(1px-2px)", -1],
    ])("reads %s", (length, pixels) => {
        expect(getPixelsFromLength(length)).toBeCloseTo(pixels)
    })

    it.each([
        `calc(globalThis["ranInTheApp"] = 7)`,
        `calc((() => { globalThis["ranInTheApp"] = 7; return 7 })())`,
        "calc(1px + )",
        "calc((1px)",
        "calc(1px 2px)",
        "calc(1px / 0)",
        "calc()",
    ])("runs no code and gives 0 for %s", length => {
        expect(getPixelsFromLength(length)).toBe(0)
        expect(globalThis).not.toHaveProperty("ranInTheApp")
    })
})
