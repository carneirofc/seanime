import { ExtensionRepo_AllExtensions } from "@/api/generated/types"
import { useGetAllExtensions } from "@/api/hooks/extensions.hooks"
import { SelectOption } from "@/components/ui/select"
import React from "react"

export type MissingProvider = {
    id: string
    name: string
    reason: "disabled" | "installed, but could not be loaded" | "not installed"
}

/**
 * Returns the chosen provider if it is not among the loaded ones, and why.
 * The choice itself is never reset: a disabled or broken extension may come back.
 */
export function getMissingProvider(
    providerId: string | null | undefined,
    loadedProviders: { id: string }[] | undefined,
    allExtensions: ExtensionRepo_AllExtensions | undefined,
): MissingProvider | null {
    // "none" and "-" are the options for no provider and an automatic choice
    if (!providerId || providerId === "none" || providerId === "-") return null
    if (!loadedProviders || !allExtensions || loadedProviders.some(ext => ext.id === providerId)) return null

    const disabled = allExtensions.disabledExtensions?.find(ext => ext.id === providerId)
    if (disabled) return { id: providerId, name: disabled.name || providerId, reason: "disabled" }

    const invalid = [
        ...(allExtensions.invalidExtensions ?? []),
        ...(allExtensions.invalidUserConfigExtensions ?? []),
    ].find(ext => ext.id === providerId)
    if (invalid) return { id: providerId, name: invalid.extension?.name || providerId, reason: "installed, but could not be loaded" }

    return { id: providerId, name: providerId, reason: "not installed" }
}

export function useMissingProvider(providerId: string | null | undefined, loadedProviders: { id: string }[] | undefined) {
    const { data: allExtensions } = useGetAllExtensions(false)
    return React.useMemo(() => getMissingProvider(providerId, loadedProviders, allExtensions), [providerId, loadedProviders, allExtensions])
}

/**
 * Keeps the missing provider visible in a select, which shows nothing for a value without an option
 */
export function withMissingProviderOption<T extends SelectOption>(options: T[], missing: MissingProvider | null): (T | SelectOption)[] {
    if (!missing) return options
    return [{ value: missing.id, label: `${missing.name} (unavailable)` }, ...options]
}
