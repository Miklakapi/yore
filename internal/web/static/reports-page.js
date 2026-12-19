import { LitElement, html, css, nothing } from './lit-all.min.js'
import { call } from './api.js'
import { day } from './format.js'
import { lastMonth, monthOf, nameOf, thisMonth } from './months.js'
import { regenerateMonths } from './regenerate-months.js'
import { controls, glass } from './styles.js'
import './report-view.js'

// The month is in the address, so a link can point at a report.
const addressed = () => (/^#\d{4}-\d{2}$/.test(location.hash) ? location.hash.slice(1) : lastMonth())

const monthName = (month) => nameOf(month, { month: 'long' })

class ReportsPage extends LitElement {
    static properties = {
        month: { state: true },
        year: { state: true },
        reported: { state: true },
        shown: { state: true },
        message: { state: true },
        selected: { state: true }, // Months to regenerate at once, null outside of selecting.
        progress: { state: true },
    }

    static styles = [
        controls,
        glass,
        css`
            :host {
                display: block;
            }

            header {
                position: sticky;
                z-index: 1;
                top: 8px;
                display: flex;
                flex-wrap: wrap;
                align-items: center;
                gap: 8px 16px;
                padding: 8px 14px;
            }

            h1 {
                display: flex;
                align-items: center;
                gap: 8px;
                margin: 0;
                font-size: 17px;
            }

            nav {
                display: grid;
                flex: 1;
                grid-template-columns: repeat(12, 1fr);
                gap: 4px;
            }

            nav button {
                padding-inline: 0;
            }

            .reported {
                border-color: var(--pale);
                background: var(--pale);
            }

            .current {
                border-style: dashed;
                border-color: var(--accent);
            }

            [aria-current] {
                border-color: var(--accent);
                background: var(--accent);
                color: #fff;
            }

            [aria-current]:not(:disabled):hover {
                background: var(--accent);
            }

            [aria-pressed='true'] {
                position: relative;
                overflow: hidden;
                border-color: #8f7cc6;
                background: linear-gradient(135deg, #f6f3fd 0%, #b3a3de 30%, #fff 48%, #a695d6 66%, #e4ddf6 100%);
                box-shadow: 0 2px 8px rgb(106 85 168 / 30%);
                color: #2c2150;
                font-weight: 600;
            }

            [aria-pressed='true']::after {
                content: '';
                position: absolute;
                inset: 0;
                background: linear-gradient(110deg, transparent 35%, rgb(255 255 255 / 90%) 50%, transparent 65%);
                transform: translateX(-100%);
                animation: glint 2.8s ease-in-out infinite;
            }

            @keyframes glint {
                40%,
                100% {
                    transform: translateX(100%);
                }
            }

            .years {
                display: flex;
                align-items: center;
                gap: 4px;
            }

            .title {
                display: flex;
                flex-wrap: wrap;
                align-items: baseline;
                gap: 4px 12px;
                margin: 20px 4px 0;
            }

            h2 {
                margin: 0;
                font-size: 22px;
            }

            .title span {
                flex: 1;
                color: var(--muted);
                font-size: 12px;
            }

            .message {
                margin: 20vh 24px;
                color: var(--muted);
                text-align: center;
            }

            /* The months get rows of their own, under the rest, and the header scrolls away. */
            @media (max-width: 800px) {
                header {
                    position: static;
                    justify-content: space-between;
                }

                nav {
                    order: 1;
                    flex-basis: 100%;
                    grid-template-columns: repeat(6, 1fr);
                }
            }
        `,
    ]

    constructor() {
        super()
        this.reported = []
        this.shown = null
        this.message = ''
        this.selected = null
        this.progress = ''
    }

    connectedCallback() {
        super.connectedCallback()
        this.follow = () => this.open(addressed())
        window.addEventListener('hashchange', this.follow)
        this.follow()
    }

    disconnectedCallback() {
        window.removeEventListener('hashchange', this.follow)
        super.disconnectedCallback()
    }

    async open(month) {
        this.month = month
        this.selected = null
        this.year = Number(month.slice(0, 4))
        await this.load(() => call('GET', `reports/${month}`))
    }

    // load shows what the request answers with. A month left in the meantime is ignored.
    async load(request) {
        const month = this.month
        this.shown = null
        this.message = 'Creating the report…'

        try {
            const shown = await request()
            if (month === this.month) {
                this.shown = shown
                this.message = ''
            }
        } catch (error) {
            if (month === this.month) {
                this.refused(error)
            }
        }

        await this.list()
    }

    async list() {
        try {
            this.reported = (await call('GET', `years/${this.year}`)).months
        } catch (error) {
            this.refused(error)
        }
    }

    refused(error) {
        if (error.status === 401) {
            this.dispatchEvent(new CustomEvent('session-lost'))
            return
        }

        this.message = error.message
    }

    showYear(year) {
        this.year = year
        this.selected &&= new Set()
        this.list()
    }

    toggle(month) {
        this.selected = this.selected.symmetricDifference(new Set([month]))
    }

    selectAll() {
        this.selected = new Set(this.reported.filter((month) => month.startsWith(`${this.year}-`)))
    }

    // Lost numbers are asked about once, after all the other months are done.
    async regenerateSelected() {
        const onProgress = (current, total) => (this.progress = `Regenerating ${current} of ${total}…`)

        try {
            const { refused, failed } = await regenerateMonths([...this.selected].sort(), { onProgress })

            const lost = refused.map(({ month, lost }) => `${monthName(month)}: ${lost.join(', ')}`)
            if (lost.length && confirm(`The new reports have no data for:\n${lost.join('\n')}\nReplace the old ones anyway?`)) {
                const forced = await regenerateMonths(refused.map(({ month }) => month), { force: true, onProgress })
                failed.push(...forced.failed)
            }

            if (failed.length) {
                alert(`Not regenerated:\n${failed.map(({ month, reason }) => `${monthName(month)}: ${reason.trim()}`).join('\n')}`)
            }
        } catch (error) {
            this.refused(error)
            return
        } finally {
            this.progress = ''
        }

        this.selected = null
        await this.load(() => call('GET', `reports/${this.month}`))
    }

    // The server refuses to drop numbers, and names them, until it is forced.
    regenerate() {
        const path = `reports/${this.month}`

        this.load(async () => {
            try {
                return await call('POST', path)
            } catch (error) {
                if (error.status !== 409) {
                    throw error
                }

                const { lost } = JSON.parse(error.message)
                const replace = confirm(`The new report has no data for: ${lost.join(', ')}.\nReplace the old one anyway?`)

                return call(replace ? 'POST' : 'GET', replace ? `${path}?force` : path)
            }
        })
    }

    render() {
        return html`
            <header class="glass">
                <h1><img src="logo.svg" alt="" width="28" height="28" /> Yore</h1>
                <div class="years">
                    <button class="quiet" aria-label="Previous year" @click=${() => this.showYear(this.year - 1)}>‹</button>
                    <b>${this.year}</b>
                    <button class="quiet" aria-label="Next year" @click=${() => this.showYear(this.year + 1)}>›</button>
                </div>
                <nav>${Array.from({ length: 12 }, (_, index) => this.renderMonth(monthOf(this.year, index)))}</nav>
                <button class="quiet" @click=${() => this.dispatchEvent(new CustomEvent('log-out'))}>Log out</button>
            </header>
            ${this.shown ? this.renderReport() : html`<p class="message">${this.message}</p>`}
        `
    }

    renderMonth(month) {
        if (this.selected) {
            return this.renderChoice(month)
        }

        const state = this.reported.includes(month) ? 'reported' : month === thisMonth() ? 'current' : ''

        return html`
            <button
                class=${state}
                aria-current=${month === this.month ? 'page' : nothing}
                ?disabled=${month > thisMonth()}
                @click=${() => (location.hash = month)}
            >
                ${nameOf(month, { month: 'short' })}
            </button>
        `
    }

    // Only a month that has a report can be regenerated.
    renderChoice(month) {
        const reported = this.reported.includes(month)

        return html`
            <button
                class=${reported ? 'reported' : ''}
                aria-pressed=${this.selected.has(month)}
                ?disabled=${!reported || this.progress}
                @click=${() => this.toggle(month)}
            >
                ${nameOf(month, { month: 'short' })}
            </button>
        `
    }

    renderSelection() {
        const count = this.selected.size

        return html`
            <div class="title">
                <h2>${count === 1 ? '1 month' : `${count} months`} selected</h2>
                <span>${this.progress}</span>
                <button ?disabled=${this.progress} @click=${this.selectAll}>All</button>
                <button ?disabled=${this.progress} @click=${() => (this.selected = null)}>Cancel</button>
                <button class="primary" ?disabled=${!count || this.progress} @click=${this.regenerateSelected}>Regenerate ${count || ''}</button>
            </div>
        `
    }

    renderTitle() {
        const { report, preview } = this.shown

        return html`
            <div class="title">
                <h2>${nameOf(report.month, { month: 'long', year: 'numeric' })}</h2>
                <span>${preview ? 'Preview of the month so far, not saved' : `Created on ${day(report.created_at)}`}</span>
                ${preview
                    ? ''
                    : html`
                          <button ?disabled=${this.progress} @click=${() => (this.selected = new Set())}>Select months</button>
                          <button ?disabled=${this.progress} @click=${this.regenerate}>Regenerate</button>
                      `}
            </div>
        `
    }

    renderReport() {
        const { report, previous, preview } = this.shown

        return html`
            ${this.selected ? this.renderSelection() : this.renderTitle()}
            <report-view .report=${report} .previous=${previous} ?preview=${preview}></report-view>
        `
    }
}

customElements.define('reports-page', ReportsPage)
