import { css } from './lit-all.min.js'

export const controls = css`
    button,
    input {
        box-sizing: border-box;
        padding: 4px 10px;
        border: 1px solid var(--line);
        border-radius: 8px;
        background: var(--card);
        color: inherit;
        font: inherit;
    }

    button {
        cursor: pointer;
    }

    button:disabled {
        cursor: default;
        opacity: 0.4;
    }

    button:not(:disabled):hover {
        border-color: var(--pale);
        background-color: #fff;
    }

    button.primary {
        border-color: var(--accent);
        background: var(--accent);
        color: #fff;
    }

    button.primary:not(:disabled):hover {
        background-color: var(--accent);
        filter: brightness(1.12);
    }

    button.quiet {
        border-color: transparent;
        background: none;
        color: var(--muted);
    }

    /* Fingers need more room, and iOS zooms into inputs with a smaller font. */
    @media (pointer: coarse) {
        button,
        input {
            min-height: 36px;
            font-size: 16px;
        }
    }

    :focus-visible {
        outline: 2px solid var(--accent);
        outline-offset: 2px;
    }
`

// For components rendered in light DOM, which have no :host to keep their styles to.
export function styleTag(tag, ...styles) {
    const sheet = new CSSStyleSheet()
    sheet.replaceSync(`${tag} { ${styles.join('\n')} }`)
    document.adoptedStyleSheets.push(sheet)
}

export const glass = css`
    .glass {
        border: 1px solid rgb(255 255 255 / 70%);
        border-radius: 14px;
        background: var(--glass);
        box-shadow: 0 8px 32px rgb(36 31 51 / 8%);
        backdrop-filter: blur(24px) saturate(180%);
        -webkit-backdrop-filter: blur(24px) saturate(180%);
    }
`
