import { useListOnlinestreamProviderExtensions } from "@/api/hooks/extensions.hooks"
import { useMissingProvider } from "@/app/(main)/extensions/_lib/missing-provider"
import { __onlinestream_selectedProviderAtom } from "@/app/(main)/onlinestream/_lib/onlinestream.atoms"
import { useAtom } from "jotai/react"
import React from "react"

/**
 * Returns the provider to use for the stored choice: another one while that is not loaded, without changing the choice
 */
export function getPreferredOnlinestreamProvider(storedProvider: string | null, providerExtensions: { id: string, name: string }[] | undefined) {
    if (!providerExtensions || providerExtensions.some(p => p.id === storedProvider)) return storedProvider
    return providerExtensions.toSorted((a, b) => a.name.localeCompare(b.name))[0]?.id ?? null
}

export function useHandleOnlinestreamProviderExtensions() {

    const { data: providerExtensions } = useListOnlinestreamProviderExtensions()

    const [storedProvider, setPreferredProvider] = useAtom(__onlinestream_selectedProviderAtom)

    return {
        preferredProvider: getPreferredOnlinestreamProvider(storedProvider, providerExtensions),
        setPreferredProvider,
        missingProvider: useMissingProvider(storedProvider, providerExtensions),
        providerExtensions: React.useMemo(() => providerExtensions ?? [], [providerExtensions]),
        providerExtensionOptions: (providerExtensions ?? []).map(provider => ({
            label: provider.name,
            value: provider.id,
        })).sort((a, b) => a.label.localeCompare(b.label)),
    }

}
