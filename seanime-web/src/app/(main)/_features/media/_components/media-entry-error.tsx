import { ErrorDetails } from "@/components/shared/error-details"
import { LuffyError } from "@/components/shared/luffy-error"
import { SeaLink } from "@/components/shared/sea-link"
import { Button } from "@/components/ui/button"
import { isMediaNotFoundError } from "@/lib/helpers/error"
import React from "react"

type MediaEntryErrorProps = {
    type: "anime" | "manga"
    /** `null` when the address has no valid ID */
    mediaId: string | null
    error: unknown
    onRetry: () => void
    homeHref?: string
}

/** Shown in place of a media page whose media does not exist or could not be loaded. */
export function MediaEntryError({ type, mediaId, error, onRetry, homeHref = "/" }: MediaEntryErrorProps) {
    const isNotFound = !mediaId || isMediaNotFoundError(error)

    return (
        <LuffyError
            className="px-4 pb-10"
            title={isNotFound ? `${type === "anime" ? "Anime" : "Manga"} not found` : `Could not load this ${type}`}
        >
            <div className="space-y-4">
                <p className="text-(--muted)">
                    {!mediaId ? `The address does not contain a valid ${type} ID.`
                        : isNotFound ? `There is no ${type} with the ID ${mediaId}.`
                            : "The server could not get its details. Try again in a moment."}
                </p>
                <div className="flex gap-2 justify-center">
                    {!isNotFound && <Button intent="warning-subtle" onClick={onRetry}>Retry</Button>}
                    <SeaLink href={homeHref}>
                        <Button intent="gray-outline">Go home</Button>
                    </SeaLink>
                </div>
                {!isNotFound && <ErrorDetails error={error} />}
            </div>
        </LuffyError>
    )
}
