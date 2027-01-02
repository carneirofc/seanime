import { ErrorDetails } from "@/components/shared/error-details"
import { LuffyError } from "@/components/shared/luffy-error"
import { Button } from "@/components/ui/button"
import { useQueryClient } from "@tanstack/react-query"
import { useRouter as useTanStackRouter } from "@tanstack/react-router"
import React from "react"

interface AppErrorBoundaryProps {
    error: any
    reset?: () => void
    resetErrorBoundary?: () => void
}

export function AppErrorBoundary({ error, reset, resetErrorBoundary }: AppErrorBoundaryProps) {
    const router = useTanStackRouter({ warn: false }) as { invalidate?: () => void } | null
    const queryClient = useQueryClient()
    const pathname = typeof window !== "undefined" ? window.location.pathname : "/"

    const pathnameRef = React.useRef(pathname)

    React.useEffect(() => {
        if (pathname !== pathnameRef.current) {
            pathnameRef.current = pathname
            if (resetErrorBoundary) {
                resetErrorBoundary()
            }
            if (reset) {
                reset()
            }
        }
    }, [pathname, reset, resetErrorBoundary])

    const handleReset = () => {
        if (resetErrorBoundary) {
            resetErrorBoundary()
        }
        if (reset) {
            reset()
        }
        router?.invalidate?.()
        queryClient.invalidateQueries()
    }

    return (
        <LuffyError
            title="Something went wrong"
            className="px-4 pb-10"
        >
            <div className="space-y-4">
                <p className="text-(--muted)">
                    This page ran into an error and cannot be shown.
                </p>
                <div className="flex gap-2 justify-center">
                    <Button intent="warning-subtle" onClick={handleReset}>Retry</Button>
                    {/* Loads the app again, because its state may be what is broken */}
                    <Button intent="gray-outline" onClick={() => window.location.assign("/")}>Go home</Button>
                </div>
                <ErrorDetails error={error} />
            </div>
        </LuffyError>
    )
}
