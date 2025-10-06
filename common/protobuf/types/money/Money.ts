'use strict';

import Decimal from 'decimal.js';

import * as MoneyProto from '@common/protobuf/types';

// Shortest list of currencies defined in ISO 4217
// It normally should contain all of them
export enum Currency {
    UNKNOWN = "UNKNOWN",
    RUB = "RUB",
    USD = "USD",
    EUR = "EUR",
}

export class Money {
    private amount: Decimal;
    private currency: Currency;

    constructor(amount: Decimal.Value, currency: Currency) {
        this.amount = new Decimal(amount);
        this.currency = currency;
    }

    public toString(): string {
        return this.amount.toString() + " " + this.currency;
    }

    public toProto(): MoneyProto.Money {
        const units = Math.trunc(this.amount.toNumber());
        const nanos = this.amount.mul(new Decimal(1e9)).minus(new Decimal(units * 1e9)).toNumber();

        const m = MoneyProto.Money.create({
            currencyCode: Money.mapCurrency(this.currency),
            units: units,
            nanos: nanos,
        });

        return m;
    }

    public getAmount(): Decimal {
        return this.amount;
    }

    public getCurrency(): Currency {
        return this.currency;
    }

    public static fromProto(m: MoneyProto.Money): Money {
        const units = new Decimal(m.units);
        const nanos = new Decimal(m.nanos).div(new Decimal(1e9));

        const amount = units.add(nanos);

        return new Money(amount, Money.unmapCurrency(m.currencyCode));
    }

    public static unmapCurrency(v: MoneyProto.Currency): Currency {
        switch (v) {
            case MoneyProto.Currency.RUB:
                return Currency.RUB
            case MoneyProto.Currency.USD:
                return Currency.USD
            case MoneyProto.Currency.EUR:
                return Currency.EUR
        }
        throw new Error("unknown currency " + v);
    }

    public static mapCurrency(v: Currency): MoneyProto.Currency {
        switch (v) {
            case Currency.RUB:
                return MoneyProto.Currency.RUB
            case Currency.USD:
                return MoneyProto.Currency.USD
            case Currency.EUR:
                return MoneyProto.Currency.EUR
        }
        throw new Error("unknown currency " + v);
    }
};

export default Money;
