type ObjectDescriptor<T, F> = F & ThisType<T & F>;
type ExtendedModel<T extends object, F> = T & F;
type ModelFunctions = Record<string, (...args: any[]) => unknown>;
type ModelFactoryClass<T extends object, F> = Function & {
    new: (d: T, f?: F) => ExtendedModel<T, F>;
};

export class GenericModel<T extends object, F> {
    constructor(
        private data: T,
        private fns?: F & ModelFunctions,
    ) {}

    protected static createInstance<T extends object, F>(
        data: T,
        fns?: F & ModelFunctions,
    ): ExtendedModel<T, F> {
        const instance = new GenericModel<T, F>(data, fns);

        const keys = Object.keys(data) as Array<keyof T>;
        for (const key of keys) {
            Object.defineProperty(instance, key, {
                get: () => instance.data[key],
                set: (value:any) => instance.data[key] = value,
            });
        }

        if (fns) {
            const fnKeys = Object.keys(fns) as Array<keyof F>;
            for (const key of fnKeys) {
                Object.defineProperty(instance, key, {
                    value: (...args: any[]) => {
                        return instance.fns![key].call(instance, ...args);
                    },
                });
            }
        }

        return instance as unknown as ExtendedModel<T, F>;
    }
}

export function modelFactory<T extends object>() {
    return function<F>(fns?: F & ObjectDescriptor<T, F>): ModelFactoryClass<T, F> {
        return class extends GenericModel<T, F> {
            static new(data: T): ExtendedModel<T, F> {
                return GenericModel.createInstance<T, F>(data, fns as F & ModelFunctions);
            }
        }
    }
}

export type Model<T extends { new: (...args: any[]) => unknown }> = ReturnType<T["new"]>;
