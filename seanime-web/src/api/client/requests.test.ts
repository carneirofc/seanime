import { AxiosError } from "axios"
import { describe, expect, it } from "vitest"
import { _handleSeaError } from "./requests"

function failed(data: unknown, status = 404, url = "http://127.0.0.1:43211/api/v1/library/disk-usage?token=secret") {
    return {
        config: { method: "get", url },
        response: status ? { status, data } : undefined,
    } as unknown as AxiosError<{ error: string }>
}

describe("_handleSeaError", () => {
    it("names the request when the response has no error message", () => {
        const text = "Request failed with status 404 (GET /api/v1/library/disk-usage)"
        // Echo's answer for an unknown route
        expect(_handleSeaError(failed({ message: "Not Found" }))).toBe(text)
        expect(_handleSeaError(failed(""))).toBe(text)
        expect(_handleSeaError(failed(undefined, 502, "/api/v1/status"))).toBe("Request failed with status 502 (GET /api/v1/status)")
    })

    it("says when there was no response", () => {
        expect(_handleSeaError(failed(undefined, 0))).toBe("No response from the server (GET /api/v1/library/disk-usage)")
    })

    it("keeps the messages of the server", () => {
        expect(_handleSeaError(failed({ error: "library path is empty" }, 500))).toBe("Error: library path is empty")
        expect(_handleSeaError(failed("bad gateway", 502))).toBe("Server Error: bad gateway")
        expect(_handleSeaError(failed({ error: "no cached data" }, 500))).toBe("")
    })
})
