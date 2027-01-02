import { describe, expect, it } from "vitest"
import { getMediaIdParam, mediaIdParamSchema } from "./media-id"

describe("media ID in the address", () => {
    it.each([["154587", "154587"], ["2147483999", "2147483999"]])("accepts %s", (id, expected) => {
        expect(getMediaIdParam(new URLSearchParams({ id }))).toBe(expected)
    })

    it.each(["abc", "", "0", "-1", "1.5", "undefined", "1e999"])("treats %j as missing", id => {
        expect(getMediaIdParam(new URLSearchParams({ id }))).toBeNull()
    })

    it("does not fail the route", () => {
        expect(getMediaIdParam(new URLSearchParams())).toBeNull()
        expect(mediaIdParamSchema.parse("abc")).toBeUndefined()
        expect(mediaIdParamSchema.parse(undefined)).toBeUndefined()
    })
})
