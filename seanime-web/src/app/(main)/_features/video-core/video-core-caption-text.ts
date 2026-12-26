import { ParsedCaptionsResult, parseText } from "media-captions"

/**
 * CaptionsRenderer decodes the entities of a cue once and assigns the result to innerHTML, so
 * text that must stay text is escaped twice.
 */
export function escapeCueText(text: string): string {
    return text.replaceAll("&", "&amp;").replaceAll("\"", "&amp;quot;")
}

export function unescapeCueText(text: string): string {
    return text.replaceAll("&amp;quot;", "\"").replaceAll("&amp;", "&")
}

export async function parseCaptions(content: string): Promise<ParsedCaptionsResult> {
    const captions = await parseText(content)
    for (const cue of captions.cues) {
        cue.text = escapeCueText(cue.text)
    }
    return captions
}
