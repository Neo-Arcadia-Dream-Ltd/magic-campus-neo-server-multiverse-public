// Plain browser-compatible TypeScript, served without a transpilation step.
function syncPrivacy() {
    for (const form of document.forms) {
        const toggle = form.elements.namedItem("private")
        const prices = form.querySelector("fieldset.prices")
        if (toggle instanceof HTMLInputElement && prices instanceof HTMLFieldSetElement) {
            prices.disabled = toggle.checked
            if (toggle.checked) {
                const free = prices.querySelector('input[value="free"]')
                if (free instanceof HTMLInputElement) free.checked = true
            }
        }
    }
}
document.addEventListener("change", syncPrivacy)
window.addEventListener("pageshow", syncPrivacy)
syncPrivacy()
