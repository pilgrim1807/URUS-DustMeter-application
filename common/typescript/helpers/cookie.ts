export type CookieOptions = {
  expires?: Date;
  path?: string;
  domain?: string;
  secure?: boolean;
  sameSite?: 'strict' | 'lax' | 'none';
};

export const getCookie = (name: string): string | undefined => {
  const cookieValue = document.cookie
    .split(';')
    .map((cookie) => cookie.trim())
    .find((cookie) => cookie.startsWith(name + '='));

  if (cookieValue) {
    return cookieValue.split('=')[1];
  }

  return undefined;
};

export const setCookie = (name: string, value: string, options: CookieOptions = {}): void => {
  let cookieString = `${name}=${value}`;

  cookieString += options.expires ? `; expires=${options.expires.toUTCString()}` : '';
  cookieString += options.path ? `; path=${options.path}` : '/';
  cookieString += options.domain ? `; domain=${options.domain}` : '';
  cookieString += options.secure ? '; secure' : '';
  cookieString += options.sameSite ? `; sameSite=${options.sameSite}` : '';

  document.cookie = cookieString;
};

export const deleteCookie = (name: string, options: Pick<CookieOptions, 'domain' | 'path'> = {}): void => {
  const expires = new Date(0);

  setCookie(name, '', { expires, ...options });
};
