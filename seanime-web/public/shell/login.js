(function () {
    var params = new URLSearchParams(window.location.search)

    var messages = {
        idp_denied: "The identity provider denied the request.",
        not_allowed: "This account is not allowed on this server.",
        oidc_failed: "Sign-in failed. Please try again.",
    }
    var error = params.get("error")
    if (error) {
        var el = document.getElementById("err")
        el.textContent = messages[error] || "Sign-in failed."
        el.hidden = false
    }

    var signin = document.getElementById("signin")
    var redirect = params.get("redirect")
    if (redirect && redirect.charAt(0) === "/" && redirect.charAt(1) !== "/") {
        signin.href = "/api/v1/auth/oidc/login?redirect=" + encodeURIComponent(redirect)
    }

    fetch("/api/v1/status", { credentials: "same-origin" })
        .then(function (res) { return res.json() })
        .then(function (json) {
            var name = json && json.data && json.data.authProviderName
            if (name) signin.textContent = "Sign in with " + name
        })
        .catch(function () {})
})()
