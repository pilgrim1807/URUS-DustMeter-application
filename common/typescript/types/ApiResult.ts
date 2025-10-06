export default class ApiResult<T, E extends Error = Error> {
    private value?: T;
    private error?: E;

    constructor(value?: T, error?: E) {
        this.value = value;
        this.error = error;
    }

    public getValue(): T | undefined {
        return this.value;
    }

    public getError(): E | undefined {
        return this.error;
    }

    public ok(cb: (v: T) => void): void {
        if (!this.error && this.value) cb(this.value);
    }

    public err(cb: (v: E) => void): void {
        if (this.error) cb(this.error);
    }
}
