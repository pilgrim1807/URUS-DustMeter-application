import { modelFactory, Model } from './ModelFactory';

/* Basic model with just few fields */
interface BasicModel {
    name: string;
    numeric: number;
    optional?: string;
}
const BasicModel = modelFactory<BasicModel>()();

/* Model with fields and methods */
interface ModelWithMethodsI {
    firstName: string;
    lastName: string;
    age: number;
}
const ModelWithMethods = modelFactory<ModelWithMethodsI>()({
    getName() {
        return [this.firstName, this.lastName].join(' ');
    },
    prefixAge(prefix: string) {
        return `${prefix}: ${this.age}`;
    },
    getAgeAndName() {
        return {
            age: this.age,
            name: this.getName(),
        };
    },
});
type ModelWithMethods = Model<typeof ModelWithMethods>;

describe('Model factory', () => {
    it('create basic model and get values', () => {
        const instance = BasicModel.new({
            name: 'test',
            numeric: 10,
        });

        expect(instance.name).toEqual('test');
        expect(instance.numeric).toEqual(10);
        expect(instance.optional).toEqual(undefined);
    });

    it('create basic model and set values', () => {
        const instance = BasicModel.new({
            name: 'test',
            numeric: 10,
        });

        instance.name = 'test2';
        instance.numeric = 11;

        expect(instance.name).toEqual('test2');
        expect(instance.numeric).toEqual(11);
    });

    it('create model with methods and get values', () => {
        const instance = ModelWithMethods.new({
            firstName: 'John',
            lastName: 'Smith',
            age: 42,
        });

        expect(instance.firstName).toEqual('John');
        expect(instance.lastName).toEqual('Smith');
        expect(instance.age).toEqual(42);
        expect(instance.getName()).toEqual('John Smith');
        expect(instance.prefixAge('Age')).toEqual('Age: 42');
        expect(instance.getAgeAndName()).toEqual({
            age: 42,
            name: 'John Smith',
        });
    });
});
