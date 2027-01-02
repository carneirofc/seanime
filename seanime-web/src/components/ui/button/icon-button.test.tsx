import { Button, IconButton } from "@/components/ui/button"
import { Tooltip } from "@/components/ui/tooltip"
import { VerticalMenu } from "@/components/ui/vertical-menu"
import { renderToStaticMarkup } from "react-dom/server"
import { describe, expect, it } from "vitest"

describe("IconButton", () => {
    it("shows its name on hover", () => {
        const html = renderToStaticMarkup(<IconButton aria-label="Refresh" icon={<svg />} />)
        expect(html).toContain("aria-label=\"Refresh\"")
        expect(html).toContain("title=\"Refresh\"")
    })

    it("keeps an explicit title", () => {
        const html = renderToStaticMarkup(<IconButton aria-label="Refresh" title="Refresh the list" icon={<svg />} />)
        expect(html).toContain("title=\"Refresh the list\"")
        expect(html).not.toContain("title=\"Refresh\"")
    })

    it("leaves the hover text to a surrounding tooltip", () => {
        const html = renderToStaticMarkup(
            <Tooltip trigger={<span><IconButton aria-label="Refresh" icon={<svg />} /></span>}>Refresh</Tooltip>,
        )
        expect(html).toContain("aria-label=\"Refresh\"")
        expect(html).not.toContain("title=")
    })
})

describe("Button", () => {
    it("keeps its name when the text is hidden on small screens", () => {
        const html = renderToStaticMarkup(<Button hideTextOnSmallScreen>Scan</Button>)
        expect(html).toMatch(/<span class="[^"]*max-md:sr-only[^"]*">Scan</)
        expect(html).not.toMatch(/<span class="(?:[^"]* )?hidden[ "]/)
    })
})

describe("VerticalMenu", () => {
    it("names its items when collapsed", () => {
        const html = renderToStaticMarkup(<VerticalMenu collapsed items={[{ name: "Settings", onClick: () => { } }]} />)
        expect(html).toContain("<span class=\"sr-only\">Settings</span>")
    })
})
