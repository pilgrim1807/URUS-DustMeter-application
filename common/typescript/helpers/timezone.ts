export const getFormattedTimeZoneUtcOffset = (offset: number): string => {
  const plusMinus = offset <= 0 ? '+' : '-';
  const hours = ('0' + Math.floor(Math.abs(offset) / 60)).slice(-2);
  const minutes = ('0' + (offset % 60)).slice(-2);
  return `${plusMinus}${hours}${minutes}`;
};
