export enum ErrorType {
  Fatal = 'fatal',
  Error = 'error',
  Warning = 'warning',
}

export interface ErrorI {
  errorMessage?: string;
  errorType?: ErrorType;
  message?: string;
}

export abstract class GenericError extends Error implements ErrorI {
  public errorMessage?: string;
  public errorType?: ErrorType;
}
