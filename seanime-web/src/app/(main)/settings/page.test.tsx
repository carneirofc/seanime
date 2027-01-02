import { serverStatusAtom } from "@/app/(main)/_atoms/server-status.atoms"
import { THEME_DEFAULT_VALUES } from "@/lib/theme/theme-hooks"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { createStore, Provider } from "jotai"
import { renderToStaticMarkup } from "react-dom/server"
import { expect, it, vi } from "vitest"
import Page from "./page"

const { saveSettings, form } = vi.hoisted(() => ({
    saveSettings: vi.fn(),
    form: { onSubmit: async (_: object) => {} },
}))

vi.mock("@/lib/navigation", () => ({ useRouter: () => ({}), usePathname: () => "/settings", useSearchParams: () => new URLSearchParams() }))
vi.mock("@/lib/search-param-sync", () => ({ useSearchParamSync: () => {} }))
vi.mock("@/api/hooks/settings.hooks", async original => ({
    ...await original<object>(),
    useSaveSettings: () => ({ mutateAsync: saveSettings }),
}))
vi.mock("@/components/ui/form", async original => ({
    ...await original<object>(),
    Form: (props: typeof form) => {
        form.onSubmit = props.onSubmit
        return null
    },
}))

it("keeps the screenshot folder, which is set in the player", async () => {
    const store = createStore()
    store.set(serverStatusAtom, { settings: { mediaPlayer: { screenshotDir: "/pictures" } } } as never)
    renderToStaticMarkup(<Provider store={store}><QueryClientProvider client={new QueryClient()}><Page /></QueryClientProvider></Provider>)

    await form.onSubmit(THEME_DEFAULT_VALUES)

    expect(saveSettings.mock.calls[0][0].mediaPlayer.screenshotDir).toBe("/pictures")
})
