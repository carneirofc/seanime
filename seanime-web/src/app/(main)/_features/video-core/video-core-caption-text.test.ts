import { parseText, renderVTTCueString } from "media-captions"
import { describe, expect, it } from "vitest"
import { escapeCueText, parseCaptions, unescapeCueText } from "./video-core-caption-text"

const vtt = (text: string) => `WEBVTT\n\n00:00:01.000 --> 00:00:02.000\n${text}\n`

const rendered = async (text: string) => renderVTTCueString((await parseCaptions(vtt(text))).cues[0]!)

describe("caption text", () => {
    it("is needed because the renderer decodes entities into markup", async () => {
        const { cues } = await parseText(vtt("&lt;img src=x onerror=alert(1)&gt;"))
        expect(renderVTTCueString(cues[0]!)).toBe("<img src=x onerror=alert(1)>")
    })

    it.each([
        ["escaped markup", "&lt;img src=x onerror=alert(1)&gt;", "&lt;img src=x onerror=alert(1)&gt;"],
        ["double escaped markup", "&amp;lt;img src=x&amp;gt;", "&amp;lt;img src=x&amp;gt;"],
        ["a plain ampersand", "Tom & Jerry", "Tom & Jerry"],
        ["quotes", "\"Hi\"", "&quot;Hi&quot;"],
        ["formatting", "<b>bold</b>", "<b>bold</b>"],
    ])("renders %s as text", async (_, text, html) => {
        expect(await rendered(text)).toBe(html)
    })

    it("keeps a voice or class name inside its attribute", async () => {
        const voice = await rendered("<v A\" onmouseover=\"alert(1)>hi</v>")
        const className = await rendered("<c.a\"/onmouseover=\"alert(1)>hi</c>")
        for (const html of [voice, className]) {
            const openingTag = html.slice(0, html.indexOf(">"))
            expect(openingTag.replaceAll(/="[^"]*"/g, "")).not.toMatch(/onmouseover/)
        }
    })

    it("can be restored for drawing on a canvas", () => {
        const text = "a & \"b\" &lt;c&gt; &amp;"
        expect(unescapeCueText(escapeCueText(text))).toBe(text)
    })
})
