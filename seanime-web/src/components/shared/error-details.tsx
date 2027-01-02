import { getErrorDetails } from "@/lib/helpers/error"
import React from "react"

/** Collapsed technical description of an error. */
export function ErrorDetails({ error }: { error: unknown }) {
    const details = getErrorDetails(error)
    if (!details) return null

    return (
        <details data-error-details className="text-sm text-(--muted) max-w-xl mx-auto">
            <summary className="cursor-pointer">Technical details</summary>
            <pre className="mt-2 max-h-48 overflow-auto rounded-md border bg-gray-950 p-3 text-left text-xs whitespace-pre-wrap wrap-break-word">
                {details}
            </pre>
        </details>
    )
}
