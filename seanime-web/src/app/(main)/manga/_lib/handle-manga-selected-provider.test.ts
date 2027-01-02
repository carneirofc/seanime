import { describe, expect, it } from "vitest"
import { getDefaultMangaProvider } from "./handle-manga-selected-provider"

const extensions = [{ id: "local-manga" }, { id: "one" }, { id: "two" }]

describe("getDefaultMangaProvider", () => {
    it("returns the chosen default", () => {
        expect(getDefaultMangaProvider("two", extensions)).toEqual({ id: "two", loaded: true })
    })

    it("does not replace a chosen default that is not loaded", () => {
        expect(getDefaultMangaProvider("gone", extensions)).toEqual({ id: "gone", loaded: false })
    })

    it("prefers an online source when no default is chosen", () => {
        expect(getDefaultMangaProvider("", extensions)).toEqual({ id: "one", loaded: true })
        expect(getDefaultMangaProvider(undefined, [{ id: "local-manga" }])).toEqual({ id: "local-manga", loaded: true })
        expect(getDefaultMangaProvider("", [])).toEqual({ id: null, loaded: false })
    })
})
