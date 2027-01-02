import { describe, expect, it } from "vitest"
import { getPreferredOnlinestreamProvider } from "./handle-onlinestream-providers"

const extensions = [{ id: "z", name: "Alpha" }, { id: "a", name: "Beta" }]

describe("getPreferredOnlinestreamProvider", () => {
    it("keeps the stored choice while it is loaded, or before the list is", () => {
        expect(getPreferredOnlinestreamProvider("a", extensions)).toBe("a")
        expect(getPreferredOnlinestreamProvider("gone", undefined)).toBe("gone")
    })

    it("uses the first option instead of a missing provider", () => {
        expect(getPreferredOnlinestreamProvider("gone", extensions)).toBe("z")
        expect(getPreferredOnlinestreamProvider(null, extensions)).toBe("z")
        expect(getPreferredOnlinestreamProvider("gone", [])).toBeNull()
    })
})
