import { Timestamp } from 'city_urus/google/protobuf/timestamp';
import { Date as DateProto } from '@common/protobuf/types';
import { UTCDate } from '@common/typescript/types';

export function timestampToProto(date: Date): Timestamp {
    const timeMS = date.getTime();
    const actualTimestamp = Timestamp.create({
        seconds: Math.floor(timeMS / 1000),
        nanos: Math.floor((timeMS % 1000) * 1e6),
    });

    return actualTimestamp;
}

export function protoToTimestamp(proto: Timestamp): Date {
    return Timestamp.toDate(proto);
}

export function dateToProto(date: UTCDate): DateProto {
    return DateProto.create(date);
}

export function protoToDate(proto: DateProto): UTCDate {
    return new UTCDate(proto.year, proto.month, proto.day);
}
