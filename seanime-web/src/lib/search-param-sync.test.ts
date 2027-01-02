import { describe, expect, it } from "vitest"
import { resolveSearchParamSync } from "./search-param-sync"

describe("resolveSearchParamSync", () => {
    it("follows an address that carries another state", () => {
        expect(resolveSearchParamSync({ addressKey: "b", stateKey: "a", addressChanged: true, pendingKeys: [] })).toBe("read")
    })

    it("writes the state into an address without one", () => {
        expect(resolveSearchParamSync({ addressKey: null, stateKey: "a", addressChanged: true, pendingKeys: [] })).toBe("write")
    })

    it("writes a state that changed on the page", () => {
        expect(resolveSearchParamSync({ addressKey: "a", stateKey: "b", addressChanged: false, pendingKeys: [] })).toBe("write")
    })

    it("writes each state once", () => {
        expect(resolveSearchParamSync({ addressKey: "a", stateKey: "b", addressChanged: false, pendingKeys: ["b"] })).toBe("pending")
    })

    it("does not undo a newer change when an earlier write arrives", () => {
        expect(resolveSearchParamSync({ addressKey: "b", stateKey: "c", addressChanged: true, pendingKeys: ["b"] })).toBe("write")
        expect(resolveSearchParamSync({ addressKey: "b", stateKey: "c", addressChanged: true, pendingKeys: ["b", "c"] })).toBe("pending")
    })

    it("does nothing when both agree", () => {
        expect(resolveSearchParamSync({ addressKey: "a", stateKey: "a", addressChanged: true, pendingKeys: ["a"] })).toBe("synced")
    })
})
