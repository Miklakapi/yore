import { call } from './api.js'

// Regenerates the months one by one. One that is refused or fails keeps its old report
// and does not stop the rest. Only a lost session does.
export async function regenerateMonths(months, { force = false, onProgress }) {
    const refused = []
    const failed = []

    for (const [index, month] of months.entries()) {
        onProgress(index + 1, months.length)

        try {
            await call('POST', `reports/${month}${force ? '?force' : ''}`)
        } catch (error) {
            if (error.status === 401) {
                throw error
            }

            if (error.status === 409) {
                refused.push({ month, lost: JSON.parse(error.message).lost })
            } else {
                failed.push({ month, reason: error.message })
            }
        }
    }

    return { refused, failed }
}
