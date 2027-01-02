import { MissingProvider } from "@/app/(main)/extensions/_lib/missing-provider"
import { Alert } from "@/components/ui/alert"
import React from "react"

export function MissingProviderAlert({ missing, children }: { missing: MissingProvider | null, children: React.ReactNode }) {
    if (!missing) return null

    return (
        <Alert
            data-missing-provider-alert={missing.id}
            intent="warning"
            title={`The provider “${missing.name}” is ${missing.reason}`}
            description={children}
        />
    )
}
