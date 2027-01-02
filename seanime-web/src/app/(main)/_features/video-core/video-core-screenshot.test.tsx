import { serverStatusAtom } from "@/app/(main)/_atoms/server-status.atoms"
import { ScreenshotDirModalProps } from "@/app/(main)/_features/media-core/screenshot-dir-modal"
import { vc_videoElement } from "@/app/(main)/_features/video-core/video-core-atoms"
import { createStore, Provider } from "jotai"
import { renderToStaticMarkup } from "react-dom/server"
import { beforeEach, describe, expect, it, vi } from "vitest"
import { vc_overlayFeedback } from "./video-core-overlay-display"
import { useVideoCoreScreenshot, vc_pendingScreenshotsAtom, vc_screenshotPromptOpenAtom } from "./video-core-screenshot"
import { VideoCoreScreenshotDirPrompt } from "./video-core-screenshot-prompt"

const { saveScreenshot, saveSettings, modal } = vi.hoisted(() => ({
    saveScreenshot: vi.fn(),
    saveSettings: vi.fn(),
    modal: {} as ScreenshotDirModalProps,
}))

vi.mock("@/app/(main)/_features/video-core/video-core", async () => {
    const { atom } = await import("jotai")
    return {
        // The renderer of the subtitles, which a screenshot waits for
        vc_subtitleManager: atom({ libassRenderer: { resize: () => {} } }),
        vc_anime4kManager: atom(null),
    }
})
vi.mock("@/api/hooks/videocore.hooks", () => ({ useVideoCoreSaveScreenshot: () => ({ mutateAsync: saveScreenshot }) }))
vi.mock("@/api/hooks/settings.hooks", () => ({ useSaveMediaPlayerSettings: () => ({ mutateAsync: saveSettings }) }))
vi.mock("@/app/(main)/_features/media-core/screenshot-dir-modal", () => ({
    ScreenshotDirModal: (props: ScreenshotDirModalProps) => {
        Object.assign(modal, props)
        return null
    },
}))

function setup(screenshotDir: string) {
    const video = { paused: false, videoWidth: 2, videoHeight: 2, pause: () => { video.paused = true }, play: () => { video.paused = false } }
    const store = createStore()
    store.set(serverStatusAtom, { settings: { mediaPlayer: { screenshotDir } } } as never)
    store.set(vc_videoElement, video as never)

    const player = { takeScreenshot: () => {} }
    const render = () => renderToStaticMarkup(<Provider store={store}><Player onRender={p => Object.assign(player, p)} /></Provider>)
    render()
    return { store, video, render, takeScreenshot: player.takeScreenshot }
}

function Player({ onRender }: { onRender: (player: ReturnType<typeof useVideoCoreScreenshot>) => void }) {
    onRender(useVideoCoreScreenshot())
    return <VideoCoreScreenshotDirPrompt />
}

beforeEach(() => {
    vi.resetAllMocks()
    let frame = 0
    vi.stubGlobal("document", {
        createElement: () => ({
            getContext: () => ({ drawImage: () => {} }),
            toBlob: (done: (blob: Blob) => void) => done(new Blob([`frame ${++frame}`], { type: "image/png" })),
            remove: () => {},
        }),
    })
    vi.stubGlobal("FileReader", class {
        result = ""
        onloadend = () => {}

        async readAsDataURL(blob: Blob) {
            this.result = `data:image/png;base64,${btoa(await blob.text())}`
            this.onloadend()
        }
    })
    vi.spyOn(console, "error").mockImplementation(() => {})
})

describe("takeScreenshot", () => {
    it("saves both screenshots of two quick presses and resumes the video", async () => {
        const { video, takeScreenshot } = setup("/pictures")
        takeScreenshot()
        takeScreenshot()

        await vi.waitFor(() => expect(saveScreenshot).toHaveBeenCalledTimes(2), 3000)
        expect(saveScreenshot.mock.calls.map(([v]) => [v.dir, atob(v.base64Data)])).toEqual([["/pictures", "frame 1"], ["/pictures", "frame 2"]])
        await vi.waitFor(() => expect(video.paused).toBe(false))
    })

    it("shows why a screenshot was not saved and asks for another folder", async () => {
        saveScreenshot.mockRejectedValue(new Error("permission denied"))
        const { store, render, takeScreenshot } = setup("/pictures")
        takeScreenshot()

        await vi.waitFor(() => expect(store.get(vc_screenshotPromptOpenAtom)).toBe(true), 3000)
        expect(store.get(vc_overlayFeedback)?.message).toBe("Screenshot failed")
        render()
        expect(modal.initialError).toBe("permission denied")
        expect(store.get(vc_pendingScreenshotsAtom)).toHaveLength(1)
    })
})

describe("the folder prompt", () => {
    it("saves the folder and then every waiting screenshot", async () => {
        const { store, render, takeScreenshot } = setup("")
        takeScreenshot()
        takeScreenshot()
        await vi.waitFor(() => expect(store.get(vc_pendingScreenshotsAtom)).toHaveLength(2), 3000)
        expect(store.get(vc_screenshotPromptOpenAtom)).toBe(true)
        expect(saveScreenshot).not.toHaveBeenCalled()

        render()
        await modal.onSave("/pictures")
        expect(saveSettings).toHaveBeenCalledWith({ mediaPlayer: { screenshotDir: "/pictures" } })
        expect(saveScreenshot.mock.calls.map(([v]) => atob(v.base64Data))).toEqual(["frame 1", "frame 2"])
        expect(store.get(vc_pendingScreenshotsAtom)).toHaveLength(0)
    })

    it("keeps the screenshot and passes on the reason when saving fails", async () => {
        saveScreenshot.mockRejectedValue(new Error("permission denied"))
        const { store, render, takeScreenshot } = setup("")
        takeScreenshot()
        await vi.waitFor(() => expect(store.get(vc_pendingScreenshotsAtom)).toHaveLength(1), 3000)

        render()
        await expect(modal.onSave("/pictures")).rejects.toThrow("permission denied")
        expect(store.get(vc_pendingScreenshotsAtom)).toHaveLength(1)
    })
})
