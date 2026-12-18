import { LitElement, html, css } from './lit-all.min.js'
import { call, request } from './api.js'
import { styleTag } from './styles.js'
import './auth-form.js'
import './reports-page.js'

styleTag(
    'yore-app',
    css`
    display: block;

    & > p {
        margin: 40vh 24px;
        text-align: center;
        color: var(--muted);
    }
    `,
)

class YoreApp extends LitElement {
    static properties = {
        screen: { state: true },
        error: { state: true },
    }

    constructor() {
        super()
        this.screen = ''
        this.error = ''
    }

    // The password forms have to stay out of any shadow root, so this one has none either.
    createRenderRoot() {
        return this
    }

    connectedCallback() {
        super.connectedCallback()
        this.load()
    }

    // load finds out which screen the visitor should see.
    async load() {
        this.error = ''
        try {
            const { ready } = await call('GET', 'account')
            if (!ready) {
                this.screen = 'setup'
                return
            }

            const response = await request('api/session')
            this.screen = response.ok ? 'reports' : 'login'
        } catch (error) {
            this.error = `Cannot reach Yore: ${error.message}`
        }
    }

    async logOut() {
        await fetch('api/logout', { method: 'POST' })
        this.load()
    }

    render() {
        if (this.error) {
            return html`<p>${this.error} <button @click=${this.load}>Retry</button></p>`
        }

        if (this.screen === 'reports') {
            return html`<reports-page @log-out=${this.logOut} @session-lost=${this.load}></reports-page>`
        }

        return this.screen ? html`<auth-form mode=${this.screen} @entered=${this.load}></auth-form>` : html`<p>Loading…</p>`
    }
}

customElements.define('yore-app', YoreApp)
