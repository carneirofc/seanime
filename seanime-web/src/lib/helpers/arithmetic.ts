const TOKEN = /\s*(\d+\.?\d*(?:e[+-]?\d+)?|\.\d+(?:e[+-]?\d+)?|[-+*/()])\s*/gy

function tokenize(expression: string): string[] {
    const tokens = Array.from(expression.matchAll(TOKEN))
    const consumed = tokens.reduce((length, token) => length + token[0].length, 0)
    if (consumed !== expression.length) throw new SyntaxError(`unexpected input at ${consumed}`)
    return tokens.map(token => token[1])
}

export function evaluateArithmetic(expression: string): number {
    const tokens = tokenize(expression)
    let position = 0
    const accept = (...operators: string[]) => operators.includes(tokens[position]) ? tokens[position++] : undefined

    function sum(): number {
        let value = product()
        for (let operator = accept("+", "-"); operator; operator = accept("+", "-")) {
            const right = product()
            value = operator === "+" ? value + right : value - right
        }
        return value
    }

    function product(): number {
        let value = signed()
        for (let operator = accept("*", "/"); operator; operator = accept("*", "/")) {
            const right = signed()
            value = operator === "*" ? value * right : value / right
        }
        return value
    }

    function signed(): number {
        const sign = accept("+", "-")
        if (sign) return sign === "-" ? -signed() : signed()
        if (!accept("(")) return number()
        const value = sum()
        if (!accept(")")) throw new SyntaxError("missing closing parenthesis")
        return value
    }

    function number(): number {
        const value = Number(tokens[position++])
        if (Number.isNaN(value)) throw new SyntaxError("expected a number")
        return value
    }

    const result = sum()
    if (position !== tokens.length) throw new SyntaxError("unexpected trailing input")
    if (!Number.isFinite(result)) throw new RangeError("the result is not a finite number")
    return result
}
