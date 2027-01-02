import type { ApiDocsGroup } from "@/api/generated/types"

/**
 * Groups with only the handlers that have a route.
 * The list is generated from every function in the handler files, and helpers are in it without an endpoint.
 */
export function getDocumentedGroups(groups: ApiDocsGroup[] | undefined): ApiDocsGroup[] {
    return (groups ?? [])
        .map(group => ({ ...group, handlers: group.handlers?.filter(handler => !!handler.api?.endpoint && !!handler.api.methods?.length) }))
        .filter(group => !!group.handlers?.length)
}
