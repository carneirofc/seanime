import { ExtensionRepo_AllExtensions } from "@/api/generated/types"
import { describe, expect, it } from "vitest"
import { getMissingProvider, withMissingProviderOption } from "./missing-provider"

const all = {
    extensions: [{ id: "loaded", name: "Loaded" }],
    disabledExtensions: [{ id: "off", name: "Switched off" }],
    invalidExtensions: [{ id: "broken", extension: { name: "Broken" } }],
    invalidUserConfigExtensions: [{ id: "unconfigured", extension: { name: "Unconfigured" } }],
} as unknown as ExtensionRepo_AllExtensions
const loaded = [{ id: "loaded" }]

describe("getMissingProvider", () => {
    it("names the provider and says why it is missing", () => {
        expect(getMissingProvider("gone", loaded, all)).toEqual({ id: "gone", name: "gone", reason: "not installed" })
        expect(getMissingProvider("off", loaded, all)).toEqual({ id: "off", name: "Switched off", reason: "disabled" })
        expect(getMissingProvider("broken", loaded, all)?.reason).toBe("installed, but could not be loaded")
        expect(getMissingProvider("unconfigured", loaded, all)?.name).toBe("Unconfigured")
    })

    it("reports a missing provider when no other one is installed", () => {
        expect(getMissingProvider("gone", [], all)?.id).toBe("gone")
    })

    it("has nothing to report for a loaded provider, no choice, or before the lists are loaded", () => {
        for (const id of ["loaded", "", "none", "-", null, undefined]) {
            expect(getMissingProvider(id, loaded, all)).toBeNull()
        }
        expect(getMissingProvider("gone", undefined, all)).toBeNull()
        expect(getMissingProvider("gone", loaded, undefined)).toBeNull()
    })
})

describe("withMissingProviderOption", () => {
    it("adds an option for the missing provider only", () => {
        const options = [{ value: "loaded", label: "Loaded" }]
        expect(withMissingProviderOption(options, null)).toBe(options)
        expect(withMissingProviderOption(options, getMissingProvider("gone", loaded, all))).toEqual([
            { value: "gone", label: "gone (unavailable)" },
            ...options,
        ])
    })
})
