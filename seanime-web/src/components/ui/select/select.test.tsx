import { Combobox } from "@/components/ui/combobox"
import { Select } from "@/components/ui/select"
import { renderToStaticMarkup } from "react-dom/server"
import { describe, expect, it } from "vitest"

const name = (html: string) => html.match(/<button[^>]*aria-label="([^"]*)"/)?.[1]

describe("Select", () => {
    it("is named by its label, not by its form field", () => {
        expect(name(renderToStaticMarkup(<Select name="defaultPlayer" label="Default player" options={[]} />))).toBe("Default player")
    })

    it("leaves a label that is an element to the label itself", () => {
        expect(name(renderToStaticMarkup(<Select name="player" label={<b>Player</b>} options={[]} />))).toBeUndefined()
    })

    it("uses the placeholder when it has no label", () => {
        expect(name(renderToStaticMarkup(<Select placeholder="Select a source" options={[]} />))).toBe("Select a source")
    })
})

describe("Combobox", () => {
    it("is named by its label even when the label is hidden", () => {
        expect(name(renderToStaticMarkup(
            <Combobox label="Genre" fieldLabelClass="hidden" placeholder="All genres" options={[]} emptyMessage="" />,
        ))).toBe("Genre")
    })
})
