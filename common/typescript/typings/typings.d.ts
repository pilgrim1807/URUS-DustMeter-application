// GetDictValue takes dot-notation string value and interface
// and returns value type or never if field not found
type GetDictValue<T extends string, O> =
  T extends `${infer A}.${infer B}` ?
    A extends keyof O ? GetDictValue<B, O[A]> : never
    : T extends keyof O ? O[T] : never

// GetDictValue takes dot-notation string value and interface
// and returns same dot-notation string or never if field not found
type CheckDictString<T extends string, O> =
  T extends `${infer A}.${infer B}` ?
    A extends keyof O ? `${A}.${Extract<CheckDictString<B, O[A]>, string>}` : never
    : T extends keyof O ? T : never

// DictToStringArray takes interface and returns
// union of object key tuples
// example:
// DictToStringArray<{ foo: { bar: string }, bar: string }>
// => ["foo", "bar"] | "bar"
type DictToStringArray<T> = T extends object ? (
  T extends Function ? [] :
    T extends string ? [] :
      {
        [K in keyof T]: [`${K}`, ...DictToStringArray<T[K]>]
      }[keyof T]
  ) : [];

// Join takes array of string (or union of array)
// and join it with specified string
// example: Join<["foo", "bar"], "."> => "foo.bar"
type Join<T extends string[], D extends string> =
  T extends [] ? never :
    T extends [infer F] ? F :
      T extends [infer F, ...infer R] ?
        F extends string ? `${F}${D}${Join<Extract<R, string[]>, D>}` : never
        : string;

// PathParam takes path string and returns
// union of path params
// example:
// PathParam<"/foo/:bar/:baz"> => "bar" | "baz"
// PathParam<"/foo/:bar/*"> => "bar" | "*"
// PathParam<"/foo/:bar/*/:baz"> => "bar" | "*" | "baz"
type _PathParam<Path extends string> = Path extends `${infer L}/${infer R}`
  ? _PathParam<L> | _PathParam<R>
  : Path extends `:${infer Param}`
    ? Param
    : never;
type PathParam<Path extends string> = Path extends '*'
  ? '*'
  : Path extends `${infer Rest}/*`
    ? '*' | _PathParam<Rest>
    : _PathParam<Path>;
