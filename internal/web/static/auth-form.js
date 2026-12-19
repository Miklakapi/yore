import { LitElement, html, css } from './lit-all.min.js'
import { controls, glass, styleTag } from './styles.js'

const modes = {
    setup: { title: 'Set your password', button: 'Start', path: 'api/account' },
    login: { title: 'Yore', button: 'Log in', path: 'api/login' },
}

styleTag(
    'yore-app auth-form',
    controls,
    glass,
    css`
    form {
        display: flex;
        flex-direction: column;
        gap: 12px;
        width: min(340px, calc(100vw - 48px));
        box-sizing: border-box;
        margin: 14vh auto 0;
        padding: 28px;
    }

    img {
        align-self: center;
    }

    h1 {
        margin: 0 0 4px;
        font-size: 20px;
        text-align: center;
    }

    p {
        margin: 0;
        color: var(--danger);
    }
    `,
)

class AuthForm extends LitElement {
    static properties = {
        mode: {},
        error: { state: true },
    }

    constructor() {
        super()
        this.error = ''
    }

    // Password managers do not fill fields inside a shadow root.
    createRenderRoot() {
        return this
    }

    async submit(event) {
        event.preventDefault()
        const fields = Object.fromEntries(new FormData(event.target))

        if ('repeat' in fields && fields.repeat !== fields.password) {
            this.error = 'The passwords differ'
            return
        }

        try {
            const response = await fetch(modes[this.mode].path, { method: 'POST', body: JSON.stringify(fields) })
            if (!response.ok) {
                this.error = response.status === 401 ? 'Wrong password' : await response.text()
                return
            }

            this.dispatchEvent(new CustomEvent('entered'))
        } catch (error) {
            this.error = `Cannot reach Yore: ${error.message}`
        }
    }

    render() {
        const { title, button } = modes[this.mode]
        const autocomplete = this.mode === 'setup' ? 'new-password' : 'current-password'

        return html`
            <form class="glass" @submit=${this.submit}>
                <img src="logo.svg" alt="" width="72" height="72" />
                <h1>${title}</h1>
                <input name="password" type="password" placeholder="Password" autocomplete=${autocomplete} required />
                ${this.mode === 'setup'
                    ? html`<input name="repeat" type="password" placeholder="Repeat the password" autocomplete=${autocomplete} required />`
                    : ''}
                ${this.error ? html`<p role="alert">${this.error}</p>` : ''}
                <button class="primary">${button}</button>
            </form>
        `
    }
}

customElements.define('auth-form', AuthForm)
