// A month is written as 2026-12, the way the API names it.
export const monthOf = (year, index) => `${year}-${String(index + 1).padStart(2, '0')}`

export function thisMonth() {
    const now = new Date()
    return monthOf(now.getFullYear(), now.getMonth())
}

export function lastMonth() {
    const now = new Date()
    const before = new Date(now.getFullYear(), now.getMonth() - 1)
    return monthOf(before.getFullYear(), before.getMonth())
}

export const nameOf = (month, options) => new Date(`${month}-01T00:00`).toLocaleDateString('en-GB', options)
