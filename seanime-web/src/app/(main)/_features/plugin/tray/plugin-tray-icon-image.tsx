import { SeaImage } from "@/components/shared/sea-image"
import React from "react"
import { LuCircleDashed } from "react-icons/lu"

/**
 * Icon of a tray plugin, or a neutral one when it has none or it fails to load.
 */
export function PluginTrayIconImage({ iconUrl }: { iconUrl: string | undefined }) {
    const [failedUrl, setFailedUrl] = React.useState<string>()

    if (!iconUrl || iconUrl === failedUrl) return (
        <div className="w-8 h-8 rounded-full flex items-center justify-center flex-none" data-plugin-tray-icon-image-fallback>
            <LuCircleDashed className="text-2xl" />
        </div>
    )

    return <SeaImage
        src={iconUrl}
        alt="logo"
        fill
        className="p-1 w-full h-full object-contain"
        data-plugin-tray-icon-image
        isExternal
        onError={() => setFailedUrl(iconUrl)}
    />
}
