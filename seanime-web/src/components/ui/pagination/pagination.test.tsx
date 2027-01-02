import { Pagination, PaginationTrigger } from "@/components/ui/pagination"
import { renderToStaticMarkup } from "react-dom/server"
import { expect, it } from "vitest"

it("names the pagination arrows", () => {
    const html = renderToStaticMarkup(
        <Pagination>
            <PaginationTrigger direction="previous" isChevrons />
            <PaginationTrigger direction="previous" />
            <PaginationTrigger direction="next" />
            <PaginationTrigger direction="next" isChevrons />
        </Pagination>,
    )
    expect([...html.matchAll(/aria-label="([^"]+)"/g)].map(n => n[1]))
        .toEqual(["First page", "Previous page", "Next page", "Last page"])
})
