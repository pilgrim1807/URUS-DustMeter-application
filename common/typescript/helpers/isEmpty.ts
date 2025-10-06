export const isEmpty = (val: any): boolean => {
  if (typeof val === 'undefined') {
    return true;
  }
  if (val === null || val === '') {
    return true;
  }
  if (Array.isArray(val) && val.length === 0) {
    return true;
  }
  if (typeof val === 'object' && Object.keys(val).length === 0 && val.constructor === Object) {
    return true;
  }
  if (typeof val === 'number' && isNaN(val)) {
    return true;
  }
  return false;
};
