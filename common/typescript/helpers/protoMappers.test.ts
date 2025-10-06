import { Timestamp } from 'city_urus/google/protobuf/timestamp';
import { Date as DateProto } from '@common/protobuf/types';
import { UTCDate } from '../types';
import { timestampToProto, protoToTimestamp, dateToProto, protoToDate } from './protoMappers';

describe('Proto mappers', () => {
    it('map timestamp to proto', () => {
        const date = new Date('2020-11-19T23:04:00.000Z');
        const timestampProto = timestampToProto(date);

        const timeMS = date.getTime();
        const expTimestamp = Timestamp.create({
            seconds: timeMS / 1000,
            nanos: (timeMS % 1000) * 1e6,
        });

        expect(timestampProto).toEqual(expTimestamp);
    });

    it('map proto timestamp to date object', () => {
        const expDate = new Date('2020-11-19T23:04:00.000Z');

        const timeMS = expDate.getTime();
        const proto = Timestamp.create({
            seconds: timeMS / 1000,
            nanos: (timeMS % 1000) * 1e6,
        });

        const date = protoToTimestamp(proto);
        expect(date).toEqual(expDate);
    });

    it('map UTCDate to proto', () => {
        const date = new UTCDate(2020, 12, 28);

        const exp = DateProto.create({
            year: 2020,
            month: 12,
            day: 28,
        });

        expect(dateToProto(date)).toEqual(exp);
    });

    it('map proto to UTCDate', () => {
        const proto = DateProto.create({
            year: 2020,
            month: 12,
            day: 28,
        });

        const date = new UTCDate(2020, 12, 28);

        expect(protoToDate(proto)).toEqual(date);
    });
});
