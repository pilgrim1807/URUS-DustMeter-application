import { ErrorType, GenericError } from '../errors';

export namespace ApiErrors {
  export class UnknownError extends GenericError {
    public errorMessage = 'errors.api.unknownError';

    public errorType = ErrorType.Error;
  }

  export class InvalidArgument extends GenericError {
    public errorMessage = 'errors.api.invalidArgument';

    public errorType = ErrorType.Error;
  }

  export class TimeoutExceeded extends GenericError {
    public errorMessage = 'errors.api.timeoutExceeded';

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

  export class AttachmentsResponseParsingError extends GenericError {
    public errorMessage = 'errors.attachments.responseParsingError';

    public errorType = ErrorType.Error;
  }

  export class AlreadyExists extends GenericError {
    public errorMessage = 'errors.api.alreadyExists';

    public errorType = ErrorType.Error;
  }

  export class BadRequest extends GenericError {
    public errorMessage = 'errors.api.badRequest';

    public errorType = ErrorType.Error;
  }
}
