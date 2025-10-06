import {getMimeTypeByExtension, getExtensionByMimeType } from './mimeTypes';

describe('mimetypes', () => {
  it('getMimeTypeByExtension', () => {
    expect(getMimeTypeByExtension('.doc')).toBe('application/msword');
    expect(getMimeTypeByExtension('.xls')).toBe('application/vnd.ms-excel');
    expect(getMimeTypeByExtension('.ppt')).toBe('application/vnd.ms-powerpoint');
  });

  it('getExtensionByMimeType', () => {
    expect(getExtensionByMimeType('application/msword')).toBe('.doc');
    expect(getExtensionByMimeType('application/vnd.ms-excel')).toBe('.xls');
    expect(getExtensionByMimeType('application/vnd.ms-powerpoint')).toBe('.ppt');
    expect(getExtensionByMimeType('application/pdf')).toBe('.pdf');
  });
});
