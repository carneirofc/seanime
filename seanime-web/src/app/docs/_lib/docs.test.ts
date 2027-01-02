import type { ApiDocsGroup, RouteHandler } from "@/api/generated/types"
import { describe, expect, it } from "vitest"
import { getDocumentedGroups } from "./docs"

function handler(name: string, endpoint: string, methods?: string[]): RouteHandler {
    return {
        name, trimmedName: name, filepath: "", filename: "status.go",
        api: { summary: "", endpoint, methods, returns: "", returnGoType: "", returnTypescriptType: "" },
    }
}

describe("getDocumentedGroups", () => {
    it("drops helper functions and groups that have nothing else", () => {
        const groups: ApiDocsGroup[] = [
            { filename: "abuse_limits.go", name: "abuse_limits.go", handlers: [handler("getBodyLimit", "")] },
            { filename: "status.go", name: "status.go", handlers: [handler("NewStatus", "", []), handler("HandleGetStatus", "/api/v1/status", ["GET"])] },
            { filename: "empty.go", name: "empty.go" },
        ]
        expect(getDocumentedGroups(groups).map(g => [g.filename, g.handlers?.map(h => h.name)])).toEqual([["status.go", ["HandleGetStatus"]]])
    })

    it("is empty without data", () => {
        expect(getDocumentedGroups(undefined)).toEqual([])
    })
})
