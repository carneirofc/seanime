import { useListCustomSourceExtensions } from "@/api/hooks/extensions.hooks.ts"
import { CustomLibraryBanner } from "@/app/(main)/_features/anime-library/_containers/custom-library-banner"
import { AdvancedSearchList } from "@/app/(main)/search/_components/advanced-search-list"
import { AdvancedSearchOptions } from "@/app/(main)/search/_components/advanced-search-options"
import { AdvancedSearchPageTitle } from "@/app/(main)/search/_components/advanced-search-page-title"
import { __advancedSearch_paramsAtom } from "@/app/(main)/search/_lib/advanced-search.atoms"
import { parseAdvancedSearchParams, toAdvancedSearchParams } from "@/app/(main)/search/_lib/advanced-search-params"
import { PageWrapper } from "@/components/shared/page-wrapper"
import { SeaLink } from "@/components/shared/sea-link"
import { AppLayoutGrid } from "@/components/ui/app-layout"
import { Button } from "@/components/ui/button"
import { useRouter } from "@/lib/navigation"
import { useSearchParamSync } from "@/lib/search-param-sync"
import { useAtom } from "jotai/react"
import React from "react"
import { LuCompass } from "react-icons/lu"
import { MdDataSaverOn } from "react-icons/md"

export default function Page() {
    const router = useRouter()
    const [params, setParams] = useAtom(__advancedSearch_paramsAtom)

    const { data: customSources } = useListCustomSourceExtensions()

    const isReady = useSearchParamSync({
        pathname: "/search",
        state: params,
        setState: setParams,
        fromSearch: parseAdvancedSearchParams,
        toSearch: toAdvancedSearchParams,
    })

    // Searching before that would request the previous list first
    if (!isReady) return null

    return (
        <>
            <CustomLibraryBanner discrete />
            <PageWrapper data-search-page-container className="space-y-6 px-4 md:p-8 pt-0 pb-10">
                <div className="flex items-center gap-3">
                    <SeaLink href={`/discover`}>
                        <Button leftIcon={<LuCompass className="text-xl" />} rounded intent="gray-outline" size="md">
                            Discover series
                        </Button>
                    </SeaLink>
                    {!!customSources?.length && <div data-discover-page-header-custom-source-container>
                        <SeaLink href="/custom-sources">
                            <Button
                                leftIcon={<MdDataSaverOn className="text-lg" />}
                                intent="gray-outline"
                                // size="lg"
                                className="rounded-full"
                                onClick={() => router.push("/search")}
                            >
                                Custom sources
                            </Button>
                        </SeaLink>
                    </div>}
                    {/*<h3>Discover</h3>*/}
                </div>
                <div data-search-page-title className="text-center xl:text-left">
                    <AdvancedSearchPageTitle />
                </div>
                <AppLayoutGrid cols={6} spacing="lg">
                    <AdvancedSearchOptions />
                    <div data-search-page-list className="col-span-5">
                        <AdvancedSearchList />
                    </div>
                </AppLayoutGrid>
            </PageWrapper>
        </>
    )
}
