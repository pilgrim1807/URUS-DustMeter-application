import { ErrorType, GenericError } from '../errors';

export enum ErrorCode {
  UNAUTHENTICATED = 'UNAUTHENTICATED',
  INVALID_ARGUMENT = 'INVALID_ARGUMENT',
  DEADLINE_EXCEEDED = 'DEADLINE_EXCEEDED',
  NOT_FOUND = 'NOT_FOUND',
  PERMISSION_DENIED = 'PERMISSION_DENIED',
  UNKNOWN = 'UNKNOWN',
  UNIMPLEMENTED = 'UNIMPLEMENTED',
  UNAVAILABLE = 'UNAVAILABLE'
}

export namespace ApiErrors {
  export class UnknownError extends GenericError {
    public errorMessage = 'errors.api.unknownError';

    public errorType = ErrorType.Error;
  }

  export class InvalidArgument extends GenericError {
    public errorMessage = 'errors.api.invalidArgument';

    public errorType = ErrorType.Error;
  }

  export class DeadlineExceeded extends GenericError {
    public errorMessage = 'errors.api.deadlineExceeded';

    public errorType = ErrorType.Error;
  }

  export class NotFound extends GenericError {
    public errorMessage = 'errors.api.notFound';

    public errorType = ErrorType.Error;
  }

  export class PermissionDenied extends GenericError {
    public errorMessage = 'errors.api.permissionDenied';

    public errorType = ErrorType.Error;
  }

  export class Unauthenticated extends GenericError {
    public errorMessage = 'errors.api.unauthenticated';

    public errorType = ErrorType.Error;
  }

  export class Unimplemented extends GenericError {
    public errorMessage = 'errors.api.unimplemented';

    public errorType = ErrorType.Error;
  }

  export class Unavailable extends GenericError {
    public errorMessage = 'errors.api.Unavailable';

    public errorType = ErrorType.Error;
  }
}
