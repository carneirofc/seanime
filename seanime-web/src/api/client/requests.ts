import { getServerBaseUrl } from "@/api/client/server-url"
import { probeResponseContract } from "@/lib/validation/api-contract"
import { SERVER_AUTH_TOKEN_STORAGE_KEY, serverAuthTokenAtom } from "@/app/(main)/_atoms/server-status.atoms"
import { getClientId, getClientIdProof, setClientIdentity } from "@/lib/server/client-id"
import { __clientPlatform__ } from "@/types/constants"
import { useMutation, UseMutationOptions, useQuery, UseQueryOptions } from "@tanstack/react-query"
import axios, { AxiosError, AxiosResponse } from "axios"
import { useAtomValue } from "jotai"
import { useEffect } from "react"
import { toast } from "sonner"

type SeaError = AxiosError<{ error: string }>

let authRedirectInProgress = false

type SeaQuery<D> = {
    endpoint: string
    method: "POST" | "GET" | "PATCH" | "DELETE" | "PUT"
    data?: D
    params?: D
    password?: string
}

export function useSeaQuery() {
    const password = useAtomValue(serverAuthTokenAtom)

    return {
        seaFetch: <T, D extends any = any>(endpoint: string, method: "POST" | "GET" | "PATCH" | "DELETE" | "PUT", data?: D, params?: D) => {
            return buildSeaQuery<T, D>({
                endpoint,
                method,
                data,
                params,
                password,
            })
        },
    }
}

function getSeaErrorMessage(data: unknown): string {
    if (typeof data === "string") {
        return data.trim()
    }

    if (typeof data === "object" && data !== null && "error" in data && typeof data.error === "string") {
        return data.error.trim()
    }

    return ""
}

function isAuthFailureResponse(status: number | undefined, data: unknown): boolean {
    const errorMessage = getSeaErrorMessage(data).toLowerCase()

    if (status === 401) {
        return errorMessage === "" || errorMessage.includes("unauthenticated") || errorMessage.includes("unauthorized")
    }

    return status === 429 && errorMessage.includes("too many authentication attempts")
}

function clearStoredServerAuthToken() {
    if (typeof window === "undefined") return

    try {
        window.localStorage.removeItem(SERVER_AUTH_TOKEN_STORAGE_KEY)
    }
    catch {
    }
}

function _handleAuthFailure() {
    clearStoredServerAuthToken()

    if (typeof window === "undefined") return
    if (window.location.pathname.startsWith("/public/auth")) return
    if (authRedirectInProgress) return

    authRedirectInProgress = true
    window.location.replace("/public/auth")
}

/**
 * Describes a failed request for the console.
 *
 * Never log the AxiosError itself: it carries `config.headers`, and that is where
 * buildSeaQuery puts the server credential (X-Seanime-Token). Logging the error
 * object would print that credential to the console on every failed request.
 */
function describeSeaError(error: SeaError | AxiosError | null | undefined): string {
    if (!error) return "unknown error"

    const method = error.config?.method?.toUpperCase() ?? "?"
    const url = error.config?.url ?? "?"
    const status = error.response?.status ?? "no response"

    return `${method} ${url} -> ${status}: ${getSeaErrorMessage(error.response?.data) || error.message}`
}

function checkAuthError(error: SeaError | AxiosError | null | undefined) {
    if (!error) return

    if (isAuthFailureResponse(error.response?.status, error.response?.data)) {
        _handleAuthFailure()
    }
}

/**
 * Create axios query to the server
 * - First generic: Return type
 * - Second generic: Params/Data type
 */
export async function buildSeaQuery<T, D extends any = any>(
    {
        endpoint,
        method,
        data,
        params,
        password,
    }: SeaQuery<D>): Promise<T | undefined> {
    const headers: Record<string, string> = {}

    if (password) {
        headers["X-Seanime-Token"] = password
    }

    const clientId = getClientId()
    const clientIdProof = getClientIdProof()
    if (clientId) {
        headers["X-Seanime-Client-Id"] = clientId
    }
    if (clientIdProof) {
        headers["X-Seanime-Client-Id-Proof"] = clientIdProof
    }
    if (__clientPlatform__) {
        headers["X-Seanime-Client-Platform"] = __clientPlatform__
    }

    let res: AxiosResponse<T>
    try {
        res = await axios<T>({
            url: getServerBaseUrl() + endpoint,
            method,
            data,
            params,
            headers,
            withCredentials: true,
        })
    }
    catch (error) {
        if (axios.isAxiosError(error)) {
            checkAuthError(error)
        }
        throw error
    }

    syncClientIdFromHeader(res.headers)

    const response = _handleSeaResponse<T>(res.data)

    // Development-only contract check. Reports where the generated schemas and the server
    // disagree; deliberately not awaited, and cannot alter or reject the response.
    void probeResponseContract(method, endpoint, response.data)

    return response.data
}

function syncClientIdFromHeader(headers: unknown) {
    if (!headers) return

    const clientId = getHeaderValue(headers, "x-seanime-client-id")
    const clientIdProof = getHeaderValue(headers, "x-seanime-client-id-proof")

    if (clientId) {
        setClientIdentity(clientId, clientIdProof)
    }
}

function getHeaderValue(headers: unknown, name: string): string {
    if (typeof headers === "object" && headers !== null && "get" in headers && typeof headers.get === "function") {
        const value = headers.get(name)
        if (typeof value === "string" && value.trim()) {
            return value.trim()
        }
        return ""
    }

    const rawValue = (headers as Record<string, string | string[] | undefined>)[name]
    if (typeof rawValue === "string" && rawValue.trim()) {
        return rawValue.trim()
    }

    if (Array.isArray(rawValue) && typeof rawValue[0] === "string" && rawValue[0].trim()) {
        return rawValue[0].trim()
    }

    return ""
}

type ServerMutationProps<R, V = void> = UseMutationOptions<R | undefined, SeaError, V, unknown> & {
    endpoint: string
    method: "POST" | "GET" | "PATCH" | "DELETE" | "PUT"
}

/**
 * Create mutation hook to the server
 * - First generic: Return type
 * - Second generic: Params/Data type
 */
export function useServerMutation<R = void, V = void>(
    {
        endpoint,
        method,
        ...options
    }: ServerMutationProps<R, V>) {

    const password = useAtomValue(serverAuthTokenAtom)

    return useMutation<R | undefined, SeaError, V>({
        onError: error => {
            checkAuthError(error)
            if (isAuthFailureResponse(error.response?.status, error.response?.data)) {
                return
            }
            console.log("Mutation error:", describeSeaError(error))
            const errorMsg = _handleSeaError(error)
            if (errorMsg.includes("feature disabled")) {
                toast.warning("This feature is disabled")
                return
            }
            toast.error(errorMsg)
        },
        mutationFn: async (variables) => {
            return buildSeaQuery<R, V>({
                endpoint: endpoint,
                method: method,
                data: variables,
                password: password,
            })
        },
        ...options,
    })
}


type ServerQueryProps<R, V> = UseQueryOptions<R | undefined, SeaError, R | undefined> & {
    endpoint: string
    method: "POST" | "GET" | "PATCH" | "DELETE" | "PUT"
    params?: V
    data?: V
    muteError?: boolean
}

/**
 * Create query hook to the server
 * - First generic: Return type
 * - Second generic: Params/Data type
 */
export function useServerQuery<R, V = any>(
    {
        endpoint,
        method,
        params,
        data,
        muteError,
        ...options
    }: ServerQueryProps<R | undefined, V>) {

    const password = useAtomValue(serverAuthTokenAtom)

    const props = useQuery<R | undefined, SeaError>({
        queryFn: async () => {
            return buildSeaQuery<R, V>({
                endpoint: endpoint,
                method: method,
                params: params,
                data: data,
                password: password,
            })
        },
        ...options,
    })

    useEffect(() => {
        if (!muteError && props.isError) {
            if (isAuthFailureResponse(props.error?.response?.status, props.error?.response?.data)) {
                _handleAuthFailure()
                return
            }
            console.log("Server error:", describeSeaError(props.error))
            const errorMsg = _handleSeaError(props.error)
            if (errorMsg.includes("feature disabled")) {
                return
            }
            if (!!errorMsg) {
                toast.error(errorMsg)
            }
        }
    }, [props.error, props.isError, muteError])

    return props
}

//----------------------------------------------------------------------------------------------------------------------

/**
 * Names the request that failed, for a response without an error message (e.g. an unknown route, a proxy error).
 * The query string is left out, it can hold credentials.
 */
function _describeFailedRequest(error: SeaError): string {
    const method = error.config?.method?.toUpperCase() ?? "GET"
    const path = error.config?.url?.replace(/^[a-z]+:\/\/[^/]+/i, "").split("?")[0] || "unknown address"

    if (!error.response) return `No response from the server (${method} ${path})`
    return `Request failed with status ${error.response.status} (${method} ${path})`
}

export function _handleSeaError(error: SeaError): string {
    const err = getSeaErrorMessage(error.response?.data)

    if (!err) return _describeFailedRequest(error)

    if (typeof error.response?.data === "string") return "Server Error: " + err

    if (err.includes("Too many requests"))
        return "AniList: Too many requests, please wait a moment and try again."

    try {
        const graphqlErr = JSON.parse(err) as any
        console.log("AniList error", graphqlErr)
        if (graphqlErr.graphqlErrors && graphqlErr.graphqlErrors.length > 0 && !!graphqlErr.graphqlErrors[0]?.message) {
            return "AniList error: " + graphqlErr.graphqlErrors[0]?.message
        }
        return "AniList error"
    }
    catch (e) {
        if (err.includes("no cached data") || err.includes("cache lookup failed")) {
            return ""
        }
        return "Error: " + err
    }
}

function _handleSeaResponse<T>(res: unknown): { data: T | undefined, error: string | undefined } {

    if (typeof res === "object" && !!res && "error" in res && typeof res.error === "string") {
        return { data: undefined, error: res.error }
    }
    if (typeof res === "object" && !!res && "data" in res) {
        return { data: res.data as T, error: undefined }
    }

    return { data: undefined, error: "No response from the server" }

}
