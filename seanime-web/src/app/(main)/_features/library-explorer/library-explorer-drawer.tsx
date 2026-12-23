import { __unknownMedia_drawerIsOpen } from "@/app/(main)/_features/anime-library/_containers/unknown-media-manager"
import { __unmatchedFileManagerIsOpen } from "@/app/(main)/_features/anime-library/_containers/unmatched-file-manager"
import { libraryExplorer_drawerOpenAtom } from "@/app/(main)/_features/library-explorer/library-explorer.atoms"
import { cn } from "@/components/ui/core/styling"
import { LoadingSpinner } from "@/components/ui/loading-spinner"
import { Vaul, VaulContent } from "@/components/vaul"
import { useThemeSettings } from "@/lib/theme/theme-hooks"
import { ScopeProvider } from "jotai-scope"
import { useAtom } from "jotai/react"
import React from "react"

// Loaded when the drawer opens. The drawer is part of the main layout, so a static import would put
// the explorer in the first load of every page.
const LibraryExplorer = React.lazy(() => import("@/app/(main)/_features/library-explorer/library-explorer")
    .then(m => ({ default: m.LibraryExplorer })))

export function LibraryExplorerDrawer(props: {}) {

    const ts = useThemeSettings()
    const [open, setOpen] = useAtom(libraryExplorer_drawerOpenAtom)

    return (
        <Vaul
            open={open}
            onOpenChange={v => setOpen(v)}
        >

            <VaulContent
                className={cn(
                    "bg-gray-950/95 h-[90%] lg:h-[80%] firefox:bg-gray-950/100 lg:mx-8 overflow-hidden",
                )}
                // overlayClass="bg-gray-900/80"
            >
                <ScopeProvider atoms={[__unmatchedFileManagerIsOpen, __unknownMedia_drawerIsOpen]}>
                    <React.Suspense fallback={<LoadingSpinner />}>
                        <LibraryExplorer />
                    </React.Suspense>
                </ScopeProvider>
                <div className="block lg:hidden">
                    <p className="text-center text-white text-lg font-semibold py-4">
                        Library explorer can only be rendered on larger screens.
                    </p>
                </div>
            </VaulContent>
        </Vaul>
    )

}
