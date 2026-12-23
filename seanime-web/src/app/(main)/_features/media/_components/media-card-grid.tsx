import { LuffyError } from "@/components/shared/luffy-error"
import { cn } from "@/components/ui/core/styling"
import { Skeleton } from "@/components/ui/skeleton"
import React from "react"

const gridClass = cn(
    "grid grid-cols-2 min-[768px]:grid-cols-3 min-[1080px]:grid-cols-4 min-[1320px]:grid-cols-5 min-[1750px]:grid-cols-6 min-[1850px]:grid-cols-7 5xl:grid-cols-8 gap-4",
)
const gridClassMax7 = cn(
    "grid grid-cols-2 min-[768px]:grid-cols-3 min-[1080px]:grid-cols-4 min-[1320px]:grid-cols-5 min-[1750px]:grid-cols-6 min-[1850px]:grid-cols-7 5xl:grid-cols-7 gap-4",
)
const gridClassMax6 = cn(
    "grid grid-cols-2 min-[768px]:grid-cols-3 min-[1080px]:grid-cols-4 min-[1320px]:grid-cols-5 min-[1750px]:grid-cols-6 min-[1850px]:grid-cols-6 5xl:grid-cols-6 gap-4",
)
const gridClassMax5 = cn(
    "grid grid-cols-2 min-[768px]:grid-cols-3 min-[1080px]:grid-cols-4 min-[1320px]:grid-cols-5 min-[1750px]:grid-cols-5 min-[1850px]:grid-cols-5 5xl:grid-cols-5 gap-4",
)
const gridClassMax4 = cn(
    "grid grid-cols-2 min-[768px]:grid-cols-3 min-[1080px]:grid-cols-4 min-[1320px]:grid-cols-4 min-[1750px]:grid-cols-4 min-[1850px]:grid-cols-4 5xl:grid-cols-4 gap-4",
)

type MediaCardGridProps = {
    children?: React.ReactNode
    maxCol?: number
} & React.HTMLAttributes<HTMLDivElement>

export function MediaCardGrid(props: MediaCardGridProps) {

    const {
        children,
        maxCol = 8,
        ...rest
    } = props

    if (React.Children.toArray(children).length === 0) {
        return <LuffyError title={null}>
            <p>Nothing to see</p>
        </LuffyError>
    }

    return (
        <>
            <div
                data-media-card-grid
                className={cn(
                    maxCol === 7 ? gridClassMax7 : maxCol === 6 ? gridClassMax6 : maxCol === 5 ? gridClassMax5 : maxCol === 4
                        ? gridClassMax4
                        : gridClass,
                )}
                {...rest}
            >
                {children}
            </div>
        </>
    )
}

type MediaCardLazyGridProps = {
    children: React.ReactNode
    itemCount: number
    containerRef?: React.RefObject<HTMLElement | null>
    maxCol?: number
} & React.HTMLAttributes<HTMLDivElement>;

export function MediaCardLazyGrid({
    children,
    itemCount,
    ...rest
}: MediaCardLazyGridProps) {
    if (itemCount === 0) {
        return <LuffyError title={null}>
            <p>Nothing to see</p>
        </LuffyError>
    }

    if (itemCount <= 48) {
        return (
            <MediaCardGrid {...rest}>
                {children}
            </MediaCardGrid>
        )
    }

    return (
        <MediaCardLazyGridRenderer itemCount={itemCount} {...rest}>
            {children}
        </MediaCardLazyGridRenderer>
    )
}

const colClasses = [
    { min: 0, cols: 2 },
    { min: 768, cols: 3 },
    { min: 1080, cols: 4 },
    { min: 1320, cols: 5 },
    { min: 1750, cols: 6 },
    { min: 1850, cols: 7 },
    { min: 2000, cols: 8 },
]

// One observer for every lazy item, so that an item entering or leaving the screen only renders itself
const itemListeners = new WeakMap<Element, (entry: IntersectionObserverEntry) => void>()
let itemObserver: IntersectionObserver | null = null

function observeItem(element: Element, listener: (entry: IntersectionObserverEntry) => void) {
    itemObserver ??= new IntersectionObserver(entries => {
        for (const entry of entries) {
            itemListeners.get(entry.target)?.(entry)
        }
    }, { rootMargin: "200px 0px" })

    const observer = itemObserver
    itemListeners.set(element, listener)
    observer.observe(element)

    return () => {
        observer.unobserve(element)
        itemListeners.delete(element)
    }
}

function MediaCardLazyGridItem({ children, index, alwaysVisible }: {
    children: React.ReactNode
    index: number
    alwaysVisible: boolean
}) {
    const ref = React.useRef<HTMLDivElement>(null)
    const [isOnScreen, setIsOnScreen] = React.useState(false)
    // Height of the card when it left the screen, kept by its skeleton so that the page does not move
    const [height, setHeight] = React.useState(0)

    React.useEffect(() => {
        if (!ref.current) return
        let wasOnScreen = false
        return observeItem(ref.current, entry => {
            if (wasOnScreen && !entry.isIntersecting && entry.boundingClientRect.height > 0) {
                setHeight(entry.boundingClientRect.height)
            }
            wasOnScreen = entry.isIntersecting
            setIsOnScreen(entry.isIntersecting)
        })
    }, [])

    return (
        <div
            data-media-card-lazy-grid-item
            ref={ref}
            data-index={index}
            className="transition-all duration-300 ease-in-out"
        >
            {(isOnScreen || alwaysVisible) ? (
                <div data-media-card-lazy-grid-item-content>
                    {children}
                </div>
            ) : (
                <Skeleton
                    data-media-card-lazy-grid-item-skeleton
                    className="w-full"
                    style={{
                        height: height || "300px",
                    }}
                ></Skeleton>
            )}
        </div>
    )
}

export function MediaCardLazyGridRenderer({
    children,
    itemCount,
    maxCol = 8,
    ...rest
}: MediaCardLazyGridProps) {
    // The first row is always rendered
    const firstRowCount = Math.min(colClasses.findLast(c => window.innerWidth >= c.min)?.cols ?? 8, maxCol)

    return (
        <div data-media-card-lazy-grid-renderer {...rest}>
            <div
                data-media-card-lazy-grid className={cn(
                maxCol === 7 ? gridClassMax7 : maxCol === 6 ? gridClassMax6 : maxCol === 5 ? gridClassMax5 : maxCol === 4 ? gridClassMax4 : gridClass,
            )}
            >
                {React.Children.map(children, (child, index) => (
                    <MediaCardLazyGridItem
                        key={(child as React.ReactElement)?.key ?? index}
                        index={index}
                        alwaysVisible={index < firstRowCount}
                    >
                        {child}
                    </MediaCardLazyGridItem>
                ))}
            </div>
        </div>
    )
}
