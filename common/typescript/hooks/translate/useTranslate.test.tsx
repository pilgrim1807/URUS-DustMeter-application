import React from 'react';
import { render, screen } from '@testing-library/react';
import { useTranslateFactory } from './useTranslate';

const currentLng = 'RU';
const resources = {
  [currentLng]: {
    translation: {
      testLocale: 'localeRu',
      nestedLocale: {
        testNested: 'localeNestedRu',
      }
    }
  }
}
type Locale = typeof resources['RU']['translation'];
type LocaleString = Join<DictToStringArray<Locale>, '.'>;

const { useTranslate, useTranslateUnsafe, InitLocalization } = useTranslateFactory<Locale, LocaleString>(
  resources,
  currentLng
);

describe('useTranslate hook', () => {
  it('should correct behavior', async () => {
    InitLocalization();
    const Component: React.FC = () => {
      const [Translate] = useTranslate();
      const [TranslateUnsafe] = useTranslateUnsafe();
      const unsafeTestLocale = 'testLocale';
      const unsafeTestNested = 'testNested';

      return <>
        <div data-testid="testLocale">{Translate('testLocale')}</div>
        <div data-testid="nestedLocale">{Translate('nestedLocale.testNested')}</div>

        <div data-testid="unsafeTestLocale">{TranslateUnsafe(unsafeTestLocale) as string}</div>
        <div data-testid="unsafeTestNested">{TranslateUnsafe(`nestedLocale.${unsafeTestNested}`) as string}</div>
      </>;
    };

    render(<Component />);

    expect(screen.queryByTestId('testLocale')).toEqualTextContent('localeRu');
    expect(screen.queryByTestId('nestedLocale')).toEqualTextContent('localeNestedRu');

    expect(screen.queryByTestId('unsafeTestLocale')).toEqualTextContent('localeRu');
    expect(screen.queryByTestId('unsafeTestNested')).toEqualTextContent('localeNestedRu');
  });
});
