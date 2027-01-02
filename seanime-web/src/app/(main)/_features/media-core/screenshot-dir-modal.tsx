import { DirectorySelector } from "@/components/shared/directory-selector"
import { Button } from "@/components/ui/button"
import { Modal } from "@/components/ui/modal"
import { getErrorDetails } from "@/lib/helpers/error"
import { upath } from "@/lib/helpers/upath"
import React from "react"
import { BiFolder } from "react-icons/bi"

export interface ScreenshotDirModalProps {
    open: boolean
    onClose: () => void
    /** Rejects with the reason, which is shown and keeps the modal open. */
    onSave: (path: string) => Promise<void>
    /** Why the modal opened, if something failed. */
    initialError?: string
    portalContainer?: HTMLElement | null
}

export function ScreenshotDirModal({ open, onClose, onSave, initialError, portalContainer }: ScreenshotDirModalProps) {
    const [path, setPath] = React.useState("")
    const [error, setError] = React.useState("")
    const [isSaving, setIsSaving] = React.useState(false)
    const isAbsolute = upath.isAbsolute(path)

    React.useEffect(() => {
        if (open) setError(initialError ?? "")
    }, [open, initialError])

    const handleSave = async () => {
        setError("")
        setIsSaving(true)
        try {
            await onSave(path)
            onClose()
        }
        catch (e) {
            setError(getErrorDetails(e) || "Failed to save")
        }
        finally {
            setIsSaving(false)
        }
    }

    return (
        <Modal
            open={open}
            onOpenChange={v => {
                if (!v) onClose()
            }}
            title="Screenshot Folder"
            contentClass="max-w-md space-y-4"
            portalContainer={portalContainer || undefined}
        >
            <p className="text-sm text-(--muted)">
                Select the folder where you would like to save your video screenshots.
            </p>

            <DirectorySelector
                value={path}
                onSelect={setPath}
                label="Screenshot Folder"
                leftIcon={<BiFolder className="text-(--indigo)" />}
                error={path && !isAbsolute ? "Must be an absolute path" : error}
            />

            <div className="flex justify-end gap-2 mt-4">
                <Button intent="gray-basic" onClick={onClose}>
                    Cancel
                </Button>
                <Button intent="white" onClick={handleSave} disabled={!isAbsolute} loading={isSaving}>
                    Save
                </Button>
            </div>
        </Modal>
    )
}
