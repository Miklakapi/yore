import { LitElement, html, css, nothing } from './lit-all.min.js'
import { call } from './api.js'
import { day } from './format.js'
import { lastMonth, monthOf, nameOf, thisMonth } from './months.js'
import { controls, glass } from './styles.js'
import './report-view.js'

// The month is in the address, so a link can point at a report.
const addressed = () => (/^#\d{4}-\d{2}$/.test(location.hash) ? location.hash.slice(1) : lastMonth())

class ReportsPage extends LitElement {
    static properties = {
        month: { state: true },
        year: { state: true },
        reported: { state: true },
        shown: { state: true },
        message: { state: true },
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
        this.list()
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

    renderReport() {
        const { report, previous, preview } = this.shown

        return html`
            <div class="title">
                <h2>${nameOf(report.month, { month: 'long', year: 'numeric' })}</h2>
                <span>${preview ? 'Preview of the month so far, not saved' : `Created on ${day(report.created_at)}`}</span>
                ${preview ? '' : html`<button @click=${this.regenerate}>Regenerate</button>`}
            </div>
            <report-view .report=${report} .previous=${previous} ?preview=${preview}></report-view>
        `
    }
}

customElements.define('reports-page', ReportsPage)
