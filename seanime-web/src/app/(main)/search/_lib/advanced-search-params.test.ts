import type { AdvancedSearchParams } from "@/app/(main)/search/_lib/advanced-search.atoms"
import { defaultParseSearch, defaultStringifySearch } from "@tanstack/react-router"
import { describe, expect, it } from "vitest"
import { parseAdvancedSearchParams, toAdvancedSearchParams } from "./advanced-search-params"

const defaults: AdvancedSearchParams = {
    active: true, title: null, sorting: null, status: null, genre: null, tags: null, format: null, season: null,
    year: null, minScore: null, isAdult: false, countryOfOrigin: null, type: "anime",
}

// The router turns the address into values before the page sees it
const fromAddress = (address: string) => parseAdvancedSearchParams(defaultParseSearch(address))
const throughAddress = (params: AdvancedSearchParams) => fromAddress(defaultStringifySearch(toAdvancedSearchParams(params)))

describe("parseAdvancedSearchParams", () => {
    it("returns null for an address without filters", () => {
        expect(fromAddress("")).toBeNull()
        expect(fromAddress("?title=&other=1")).toBeNull()
    })

    it.each([
        ["?title=frieren", { title: "frieren" }],
        ["?title=86", { title: "86" }],
        ["?title=true", { title: "true" }],
        ["?genre=Slice of Life&sorting=TRENDING_DESC", { genre: ["Slice of Life"], sorting: ["TRENDING_DESC"] }],
        ["?genre=Action,Comedy&tags=Magic", { genre: ["Action", "Comedy"], tags: ["Magic"] }],
        ["?sorting=SCORE_DESC&format=TV&season=WINTER&year=2020", { sorting: ["SCORE_DESC"], format: "TV", season: "WINTER", year: "2020" }],
        ["?genre=Action&format=MANGA", { genre: ["Action"], type: "manga" }],
        ["?type=manga&format=MANGA", { type: "manga", format: "MANGA" }],
    ] as [string, Partial<AdvancedSearchParams>][])("reads %s", (address, expected) => {
        expect(fromAddress(address)).toEqual({ ...defaults, ...expected })
    })

    it("ignores values that are not valid instead of throwing", () => {
        expect(fromAddress("?year=abc&type=foo&isAdult=maybe&minScore=x&title=a")).toEqual({ ...defaults, title: "a" })
    })
})

describe("toAdvancedSearchParams", () => {
    it.each([
        defaults,
        { ...defaults, title: "86" },
        { ...defaults, title: "Re:Zero & friends, part 2?" },
        { ...defaults, type: "manga", format: "MANGA", countryOfOrigin: "KR" },
        {
            ...defaults, title: "a", sorting: ["POPULARITY_DESC"], status: ["FINISHED"], genre: ["Action", "Sci-Fi"], tags: ["Magic", "School"],
            format: "TV", season: "WINTER", year: "2020", minScore: "7", isAdult: true,
        },
    ] as AdvancedSearchParams[])("survives the address %#", params => {
        expect(throughAddress(params)).toEqual(params)
    })

    it("leaves out filters that were cleared", () => {
        expect(defaultStringifySearch(toAdvancedSearchParams({ ...defaults, title: "", genre: [], format: "" as any }))).toBe("?type=anime") // what the inputs emit
    })
})
