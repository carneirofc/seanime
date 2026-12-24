import { atomWithStorage } from "jotai/utils"

// Kept apart from the calendar itself because every date picker reads it
export const weekStartsOnAtom = atomWithStorage("sea-calendar-week-starts-on", 1)
