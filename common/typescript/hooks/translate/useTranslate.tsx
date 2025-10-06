import React from 'react';
import { I18nextProvider, initReactI18next, useTranslation, UseTranslationResponse } from 'react-i18next';
import i18n, { TFuncReturn } from 'i18next';
import type { i18n as i18nT } from 'i18next';

export type LocaleStrings<Locale> = {
  [language: string]: {
    translation: Locale;
  };
};

export type TranslateFunction = UseTranslationResponse<'translation'>['t'];
export type TranslateFunctionResult = TFuncReturn<'translation', string, string, {}>;

type TranslationKey<T extends string, Locale, Default> = Default extends string ? Default : CheckDictString<T, Locale>;
type TranslationResult<T extends string, Locale, Default> = Default extends TranslateFunctionResult
  ? Default
  : GetDictValue<T, Locale>;

/**
 * Using InitLocalization for Single Locale:
 * If your application only needs to support a single locale,
 * you can use the InitLocalization function outside of any React components.
 * This function initializes the i18n instance with the provided resources for a single language, and it sets up the interpolation configuration.
 *
 * Using LocalizationProvider for Multiple Locales:
 * If your application needs to support multiple locales,
 * then you should use the LocalizationProvider component.
 * This component wraps its children with the necessary I18nextProvider,
 * which ensures that the correct i18n instance is used in each part of the React component tree.
 */

export const useTranslateFactory = <Locale extends { [key: string]: any }, KeyType extends string>(
  resources: LocaleStrings<Locale>,
  defaultLanguage: keyof LocaleStrings<Locale>
) => {
  // Using i18n.createInstance() instead of i18n object to avoid conflicts with other i18n instances
  const i18Instance: i18nT = i18n.createInstance();
  const mkUseTranslateResult = <Key extends string = KeyType, Result = unknown>(
    t: TranslateFunction,
    i18n: i18nT
  ): [
    <K extends TranslationKey<K, Locale, Key>>(key: K) => TranslationResult<K, Locale, Result>,
    (lng: keyof LocaleStrings<Locale>) => Promise<TranslateFunction>,
    keyof LocaleStrings<Locale>
  ] => {
    return [
      <K extends string>(key: K) => t(key as string) as TranslationResult<K, Locale, Result>,
      (lng: keyof LocaleStrings<Locale>) => i18n.changeLanguage(lng as string),
      i18n.language,
    ];
  };

  const useTranslate = () => {
    const [t, i18n] = useTranslation();
    return mkUseTranslateResult(t, i18n);
  };

  const useTranslateUnsafe = () => {
    const [t, i18n] = useTranslation();
    return mkUseTranslateResult<string, TranslateFunctionResult>(t, i18n);
  };

  const initOptions = {
    resources,
    lng: defaultLanguage as string,
    supportedLngs: Object.keys(resources),
    interpolation: {
      escapeValue: false,
    },
  };

  const LocalizationProvider: React.FC<{ children?: React.ReactNode }> = ({ children }) => {
    i18Instance.init(initOptions);
    return <I18nextProvider i18n={i18Instance}>{children}</I18nextProvider>;
  };

  const InitLocalization = () => {
    i18Instance.use(initReactI18next).init({
      resources,
      lng: defaultLanguage as string,
      supportedLngs: Object.keys(resources),
      interpolation: {
        escapeValue: false,
      },
    });
  };

  return {
    useTranslate,
    useTranslateUnsafe,
    InitLocalization,
    LocalizationProvider,
  };
};
