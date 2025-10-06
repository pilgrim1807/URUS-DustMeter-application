import UTCDate from './UTCDate';

describe('UTCDate type', () => {
    it('convert date to ISO string', () => {
        const date = new UTCDate(2020, 10, 22);
        expect(date.isoString).toEqual('2020-10-22T00:00:00.000Z');
        expect(date.isValid()).toBeTruthy();
    });

    it('convert to js date object', () => {
        const date = new UTCDate(2020, 10, 22);
        expect(date.asDate()).toEqual(new Date('2020-10-22T00:00:00.000Z'));
        expect(date.isValid()).toBeTruthy();
    });

    it('isValid=false if year is less than 1970', () => {
        const date = new UTCDate(1969, 10, 22);
        expect(date.isValid()).toBeFalsy();
    });

    it('isValid=false if month is out of range', () => {
        expect(new UTCDate(2020, 13, 22).isValid()).toBeFalsy();
        expect(new UTCDate(2020, 0, 22).isValid()).toBeFalsy();
        expect(new UTCDate(2020, -1, 22).isValid()).toBeFalsy();
    });

    it('isValid=false if day is out of range', () => {
        expect(new UTCDate(2021, 2, 29).isValid()).toBeFalsy();
        expect(new UTCDate(2021, 4, 31).isValid()).toBeFalsy();
        expect(new UTCDate(2021, 6, 31).isValid()).toBeFalsy();
        expect(new UTCDate(2021, 6, 31).isValid()).toBeFalsy();
        expect(new UTCDate(2021, 9, 31).isValid()).toBeFalsy();
        expect(new UTCDate(2021, 11, 31).isValid()).toBeFalsy();
        expect(new UTCDate(2021, 1, 0).isValid()).toBeFalsy();
        expect(new UTCDate(2021, 1, -1).isValid()).toBeFalsy();
    });

    it('isValid=true when 29 days is in february', () => {
        expect(new UTCDate(2020, 2, 29).isValid()).toBeTruthy();
    });

    it('add padding to day and month', () => {
        const date = new UTCDate(2020, 1, 2);
        expect(date.asDate()).toEqual(new Date('2020-01-02T00:00:00.000Z'));
        expect(date.isValid()).toBeTruthy();
    });
});
