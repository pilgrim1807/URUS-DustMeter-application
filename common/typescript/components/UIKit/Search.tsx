import React, { ChangeEventHandler, useRef, useState } from 'react';
import { CSSInterpolation } from '@emotion/serialize';
import { Icon } from '@common/typescript/components/Fragments';
import { FormElement, Input, Label } from '@common/typescript/components/UIKit';

export const Search: React.FC<{
  initial: string;
  onSearch: (text: string) => void;
  placeholder: string;
  containerStyles?: CSSInterpolation;
  debounceMs: number;
}> = ({ initial, onSearch, containerStyles, debounceMs, placeholder }) => {
  const [search, setSearch] = useState<string>(initial);
  const ref = useRef<number>();

  const searchChangeHandler: ChangeEventHandler<HTMLInputElement> = (evt) => {
    setSearch(evt.target.value);
    clearTimeout(ref.current);
    ref.current = window.setTimeout(
      () => {
        onSearch(evt.target.value);
      },
      debounceMs
    );
  };

  return (
    <FormElement css={containerStyles} block={true} floating={true}>
      <Input
        placeholder={placeholder}
        data-testid="fulltextSearch"
        type="text"
        name="fulltextSearch"
        value={search}
        onChange={searchChangeHandler}
        icon={<Icon.Search />}
        iconPosition="left"
      >
        <Label htmlFor="fulltextSearch">{placeholder}</Label>
      </Input>
    </FormElement>
  );
};
