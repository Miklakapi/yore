const number = (value) => value.toLocaleString('en-GB', { maximumFractionDigits: 2 })

export function duration(seconds) {
    const minutes = Math.round(seconds / 60)
    return minutes < 60 ? `${minutes} min` : `${Math.floor(minutes / 60)} h ${minutes % 60} min`
}

export const day = (time) => new Date(time).toLocaleDateString('en-GB', { day: 'numeric', month: 'short' })

export const moment = (time) =>
    new Date(time).toLocaleString('en-GB', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' })

export const amount = (value, unit) => (unit ? `${number(value)} ${unit}` : number(value))

// How each type of measurement is shown. "compared" is the number set against the month before,
// and "grows" tells that it gets bigger the longer the month is.
const types = {
    time_in_state: {
        value: (r) => duration(r.value),
        details: (r) => [
            `${duration(r.per_day)} a day`,
            r.longest && `longest ${duration(r.longest)}, ${day(r.at)}`,
        ],
        compared: (r) => r.per_day,
        change: (difference) => `${duration(Math.abs(difference))} a day`,
    },
    count: { value: (r) => `${number(r.value)}×`, grows: true },
    transition: {
        value: (r) => (r.value === 1 ? '1 trip' : `${number(r.value)} trips`),
        details: (r) => r.average && `${duration(r.average)} on average, ${duration(r.longest)} at most`,
        grows: true,
    },
    usage: { value: (r) => amount(r.value, r.unit), grows: true },
    energy: { value: (r) => amount(r.value, r.unit), grows: true },
    min: { value: (r) => amount(r.value, r.unit), details: (r) => moment(r.at) },
    max: { value: (r) => amount(r.value, r.unit), details: (r) => moment(r.at) },
    average: { value: (r) => amount(r.value, r.unit) },
}

export const valueOf = (result) => types[result.type].value(result)

export const detailsOf = (result) => [types[result.type].details?.(result)].flat().filter(Boolean)

// compare tells how a result differs from the month before. A number that grows with
// time is only quoted when one of the months is not whole, a difference would mislead.
export function compare(result, before, partial) {
    if (before?.value == null) {
        return null
    }

    const type = types[result.type]
    if (type.grows && (partial || result.since || before.since)) {
        return { text: `${valueOf(before)} in` }
    }

    const compared = type.compared ?? ((r) => r.value)
    const difference = compared(result) - compared(before)
    if (Math.abs(difference) < 0.005) {
        return { text: 'same as in' }
    }

    const change = type.change ?? ((d) => amount(Math.abs(d), result.unit))
    const [direction, arrow] = difference > 0 ? ['up', '▲'] : ['down', '▼']

    return { direction, change: `${arrow} ${change(difference)}`, text: 'vs' }
}
