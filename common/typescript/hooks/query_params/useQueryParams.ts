import {
  TypedSearchParams,
  TypedSearchParamsResult,
  TypedSearchParamsResultUnwrap,
  useTypedSearchParams,
} from '../typed_search_params';
import { UnwrapNested, useUnwrapOrDefaults } from '../unwrap_or_defaults';

export type MaybeParams = TypedSearchParams;
export type QueryParamsDefaults<T extends MaybeParams> = UnwrapNested<TypedSearchParamsResult<T>>;

export const useQueryParams = <T extends TypedSearchParams>(
  mappers: T,
  defaults: QueryParamsDefaults<T>
): [QueryParamsDefaults<T>, (params: Partial<TypedSearchParamsResultUnwrap<T>>) => void] => {
  const [params, setSearchParams] = useTypedSearchParams(mappers);
  const unwrapped = useUnwrapOrDefaults(params, defaults);

  return [unwrapped, setSearchParams];
};
