import { AxiosError, AxiosHeaders } from "axios"
import { describe, expect, it } from "vitest"
import { getErrorDetails, isMediaNotFoundError } from "./error"

function serverError(status: number, data: unknown) {
    const config = { headers: new AxiosHeaders() }
    return new AxiosError("Request failed", "ERR_BAD_RESPONSE", config, null, { status, statusText: "", data, headers: {}, config })
}

// As the server sends it for an ID that AniList does not know
const anilistNotFound = `anilist request failed, no cached data available: {"networkErrors":{"code":404,"message":"Response body"},"graphqlErrors":[{"message":"Not Found."}]}`

describe("isMediaNotFoundError", () => {
    it("recognises media that do not exist", () => {
        expect(isMediaNotFoundError(serverError(500, { error: anilistNotFound }))).toBe(true)
        expect(isMediaNotFoundError(serverError(500, { error: "custom source does not exist or identifier has changed" }))).toBe(true)
        expect(isMediaNotFoundError(serverError(404, null))).toBe(true)
    })

    it("does not blame the address for a failed request", () => {
        expect(isMediaNotFoundError(serverError(500, { error: anilistNotFound.replace("404", "429") }))).toBe(false)
        expect(isMediaNotFoundError(new AxiosError("Network Error"))).toBe(false)
        expect(isMediaNotFoundError(null)).toBe(false)
    })
})

describe("getErrorDetails", () => {
    it("prefers what the server said", () => {
        expect(getErrorDetails(serverError(500, { error: "disk is full" }))).toBe("disk is full")
        expect(getErrorDetails(serverError(502, "<html>"))).toBe("Request failed")
        expect(getErrorDetails(new Error("boom"))).toBe("boom")
        expect(getErrorDetails(undefined)).toBe("")
    })
})
