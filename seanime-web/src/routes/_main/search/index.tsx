import { advancedSearchParamsSchema } from "@/app/(main)/search/_lib/advanced-search-params"
import { createFileRoute } from "@tanstack/react-router"

export const Route = createFileRoute("/_main/search/")({
    validateSearch: advancedSearchParamsSchema,
})
