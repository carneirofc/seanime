import { useLocation, useNavigate } from "@tanstack/react-router"
import React from "react"

type SearchRecord = Record<string, unknown>

/**
 * Which side has to follow when the address and the state of a page are compared.
 *
 * @param addressKey - state carried by the address, `null` when it carries none
 * @param pendingKeys - states written to the address that it has not shown yet
 */
export function resolveSearchParamSync({ addressKey, stateKey, addressChanged, pendingKeys }: {
    addressKey: string | null
    stateKey: string
    addressChanged: boolean
    pendingKeys: string[]
}): "synced" | "pending" | "read" | "write" {
    if (addressKey === stateKey) return "synced"
    // A link, Back or a reload. An address this page has just written is only late, not new.
    if (addressChanged && addressKey !== null && !pendingKeys.includes(addressKey)) return "read"
    return pendingKeys.at(-1) === stateKey ? "pending" : "write"
}

/**
 * Keeps the state of a page in its address, so that a reload, a shared link and Back restore it.
 *
 * An address that carries the state wins. One that does not, like a link in the sidebar, keeps the current
 * state and gets it written. Writing replaces the history entry and leaves the scroll position alone.
 *
 * @returns false until the state reflects the address
 */
export function useSearchParamSync<T>({ pathname, state, setState, fromSearch, toSearch }: {
    pathname: string
    state: T
    setState: (state: T) => void
    /** Returns `null` when the address does not carry the state. Must not throw. */
    fromSearch: (search: SearchRecord) => T | null
    /** Has to return every key it owns, `undefined` for those to remove. */
    toSearch: (state: T) => SearchRecord
}) {
    const location = useLocation()
    const navigate = useNavigate()
    const [ready, setReady] = React.useState(false)
    const lastSearch = React.useRef<unknown>(undefined)
    const pendingKeys = React.useRef<string[]>([])

    // The location changes before the page unmounts
    const isCurrentPage = location.pathname.startsWith(pathname)
    const stateKey = JSON.stringify(toSearch(state))

    React.useLayoutEffect(() => {
        if (!isCurrentPage) return

        const addressState = fromSearch(location.search)
        const addressChanged = lastSearch.current !== location.search
        lastSearch.current = location.search

        const action = resolveSearchParamSync({
            addressKey: addressState === null ? null : JSON.stringify(toSearch(addressState)),
            stateKey,
            addressChanged,
            pendingKeys: pendingKeys.current,
        })

        if (action === "write") {
            pendingKeys.current.push(stateKey)
            navigate({
                to: pathname,
                search: (prev: SearchRecord) => ({ ...prev, ...toSearch(state) }),
                replace: true,
                resetScroll: false,
            })
        } else if (action !== "pending") {
            pendingKeys.current = []
            if (action === "read" && addressState !== null) setState(addressState)
        }

        setReady(true)
    }, [isCurrentPage, location.search, stateKey])

    return ready
}
