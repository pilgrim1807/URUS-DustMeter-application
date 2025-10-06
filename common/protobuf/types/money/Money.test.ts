'use strict';

import Decimal from 'decimal.js';
import { Money, Currency } from './Money';
import * as MoneyProto from '@common/protobuf/types';

describe('Work with money instance', () => {
    it('valid case: fraction + USD', () => {
        const m = new Money(new Decimal(13.39), Currency.USD);
        expect(m.toString()).toEqual("13.39 USD");
    });

    it('valid case: whole + EUR', () => {
        const m = new Money(new Decimal(13), Currency.EUR);
        expect(m.toString()).toEqual("13 EUR");
    });

    it('valid case: whole + RUB', () => {
        const m = new Money(new Decimal(13), Currency.RUB);
        expect(m.toString()).toEqual("13 RUB");
    });

    it('test getAmount()/getCurrency()', () => {
        const m = new Money(new Decimal(12.99), Currency.USD);
        expect(m.getAmount()).toEqual(new Decimal(12.99));
        expect(m.getCurrency()).toEqual(Currency.USD);
    });

    it('test allowed value types', () => {
        const tsc = [
            new Decimal('13.39'),
            '13.39',
            13.39,
        ];

        tsc.forEach((tc) => {
            const m = new Money(tc, Currency.USD);
            expect(m.toString()).toEqual("13.39 USD");
        });
    });

    it('test invalid values', () => {
        const tsc = ['string', ''];

        tsc.forEach((tc) => {
            expect(() => new Money(tc, Currency.USD)).toThrow(
                new Error(`[DecimalError] Invalid argument: ${tc}`)
            );
        });
    });
});

describe('Test protobuf mapping', () => {
    it('test unmapCurrency', () => {
        var tcs = [
            {
                input: MoneyProto.Currency.RUB,
                expOut: Currency.RUB,
            },
            {
                input: MoneyProto.Currency.USD,
                expOut: Currency.USD,
            },
            {
                input: MoneyProto.Currency.EUR,
                expOut: Currency.EUR,
            },

        ];

        tcs.forEach(tc => {
            const result = Money.unmapCurrency(tc.input);
            expect(result).toEqual(tc.expOut);
        });
    });

    it('test unmap unknown currency', () => {
        expect(() => {
            Money.unmapCurrency(MoneyProto.Currency.UNKNOWN);
        }).toThrowError("unknown currency 0");
    });

    it('test mapCurrency', () => {
        var tcs = [
            {
                input: Currency.RUB,
                expOut: MoneyProto.Currency.RUB,
            },
            {
                input: Currency.USD,
                expOut: MoneyProto.Currency.USD,
            },
            {
                input: Currency.EUR,
                expOut: MoneyProto.Currency.EUR,
            },
        ];

        tcs.forEach(tc => {
            const result = Money.mapCurrency(tc.input);
            expect(result).toEqual(tc.expOut);
        })
    });

    it('test map/unmap protobuf value', () => {
        const m = new Money(new Decimal(12.99), Currency.USD);
        const rm = Money.fromProto(m.toProto());

        expect(rm.toString()).toEqual("12.99 USD");
    });
});
