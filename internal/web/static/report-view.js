import { LitElement, html, css } from './lit-all.min.js'
import { amount, compare, day, detailsOf, valueOf } from './format.js'
import { nameOf } from './months.js'
import { glass } from './styles.js'

const sections = [
    { title: 'Usage', types: ['usage', 'energy'] },
    { title: 'Time', types: ['time_in_state'] },
    { title: 'Trips and counts', types: ['transition', 'count'] },
    { title: 'Readings', types: ['min', 'max', 'average'] },
]

// Usage and energy in the same unit add up to a total.
function totals(results) {
    const units = Map.groupBy(
        results.filter((r) => ['usage', 'energy'].includes(r.type) && r.value != null && r.unit),
        (r) => r.unit,
    )

    return [...units]
        .filter(([, same]) => same.length > 1)
        .map(([unit, same]) => ({
            name: `Total ${unit}`,
            type: 'usage',
            unit,
            value: same.reduce((sum, r) => sum + r.value, 0),
            since: same.map((r) => r.since).filter(Boolean).sort().at(-1),
            total: true,
        }))
}

class ReportView extends LitElement {
    static properties = {
        report: {},
        previous: {},
        preview: { type: Boolean },
    }

    static styles = [
        glass,
        css`
            :host {
                display: block;
            }

            h2 {
                margin: 20px 4px 8px;
                color: var(--muted);
                font-size: 13px;
            }

            .grid {
                display: grid;
                grid-template-columns: repeat(auto-fill, minmax(230px, 1fr));
                gap: 8px;
            }

            article {
                padding: 12px 16px;
            }

            .total {
                border-color: var(--pale);
                background: var(--card);
            }

            h3 {
                margin: 0;
                font-size: 13px;
                font-weight: 500;
            }

            strong {
                display: block;
                margin: 4px 0;
                font-size: 26px;
                font-weight: 600;
            }

            p {
                margin: 0;
                color: var(--muted);
                font-size: 12px;
            }

            .up {
                color: #3f7d4f;
            }

            .down {
                color: #b0524a;
            }

            .missing {
                color: var(--muted);
                font-size: 18px;
                font-weight: 400;
            }

            @media (max-width: 600px) {
                .grid {
                    grid-template-columns: repeat(2, minmax(0, 1fr));
                }

                article {
                    padding: 10px 12px;
                }

                strong {
                    font-size: 18px;
                }
            }
        `,
    ]

    render() {
        const results = [...totals(this.report.results), ...this.report.results]

        return sections.map((section) => {
            const own = results.filter((r) => section.types.includes(r.type))

            return own.length
                ? html`
                      <h2>${section.title}</h2>
                      <div class="grid">${own.map((r) => this.renderCard(r))}</div>
                  `
                : ''
        })
    }

    renderCard(result) {
        const missing = result.value == null

        return html`
            <article class="glass ${result.total ? 'total' : ''}">
                <h3>${result.name}</h3>
                ${missing ? html`<strong class="missing">No data</strong>` : html`<strong>${valueOf(result)}</strong>`}
                ${missing ? '' : this.renderNotes(result)}
            </article>
        `
    }

    renderNotes(result) {
        const before = this.previous && [...totals(this.previous.results), ...this.previous.results].find((r) => r.name === result.name && r.type === result.type)
        const comparison = compare(result, before, this.preview)

        return html`
            ${detailsOf(result).map((line) => html`<p>${line}</p>`)}
            ${comparison
                ? html`<p>
                      <span class=${comparison.direction ?? ''}>${comparison.change}</span>
                      ${comparison.text} ${nameOf(this.previous.month, { month: 'long' })}
                  </p>`
                : ''}
            ${result.since ? html`<p>data from ${day(result.since)}</p>` : ''}
        `
    }
}

customElements.define('report-view', ReportView)
