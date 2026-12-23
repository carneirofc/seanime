import { afterEach, describe, expect, it, vi } from "vitest"
import { isSafeUrlToOpen, isWebUrl, openTab } from "./browser"

describe("isSafeUrlToOpen", () => {
    it.each([
        "https://example.com/a?b=javascript:1",
        "http://192.168.1.2:43211/x",
        "/api/v1/image-proxy?url=x",
        "mpv://play/abc",
        "vlc://https://example.com/a.mkv",
        "magnet:?xt=urn:btih:abc",
        "blob:https://example.com/0b1c",
    ])("allows %s", url => expect(isSafeUrlToOpen(url)).toBe(true))

    it.each([
        "javascript:alert(1)",
        "JaVaScRiPt:alert(1)",
        " \u0001javascript:alert(1)",
        "java\nscript:alert(1)",
        "javascript\t:alert(1)",
        "data:text/html,<script>alert(1)</script>",
        "vbscript:x",
        "file:///etc/passwd",
        "",
        undefined,
    ])("refuses %s", url => expect(isSafeUrlToOpen(url)).toBe(false))
})

describe("isWebUrl", () => {
    it("only accepts http and https", () => {
        expect(isWebUrl("https://example.com/readme")).toBe(true)
        expect(isWebUrl("javascript:alert(1)")).toBe(false)
        expect(isWebUrl("mpv://x")).toBe(false)
        expect(isWebUrl("readme.md")).toBe(false)
        expect(isWebUrl(undefined)).toBe(false)
    })
})

describe("openTab", () => {
    afterEach(() => vi.unstubAllGlobals())

    it("opens safe links without giving the page a handle to this one", () => {
        const open = vi.fn()
        vi.stubGlobal("window", { open })

        openTab("javascript:alert(1)")
        expect(open).not.toHaveBeenCalled()

        openTab("https://example.com")
        expect(open).toHaveBeenCalledWith("https://example.com", "_blank", "noopener,noreferrer")
    })
})
