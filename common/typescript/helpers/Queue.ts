export interface IQueue<T> {
  enqueue(item: T): void;

  dequeue(): T | undefined;

  peek(): T | undefined;

  isEmpty(): boolean;

  size(): number;

  clear(): void;

  dequeueAll(): T[];
}

export class QueueNode<T> {
  constructor(public value: T, public next: QueueNode<T> | null = null) {}
}

export class Queue<T> implements IQueue<T> {
  private front: QueueNode<T> | null = null;
  private rear: QueueNode<T> | null = null;
  private count: number = 0;

  public enqueue(item: T): void {
    const newNode = new QueueNode(item);

    if (this.rear === null) {
      this.front = newNode;
      this.rear = newNode;
    } else {
      this.rear.next = newNode;
      this.rear = newNode;
    }

    this.count++;
  }

  public dequeue(): T | undefined {
    if (this.front === null) return undefined;

    const dequeuedValue = this.front.value;
    this.front = this.front.next;

    if (this.front === null) {
      this.rear = null;
    }

    this.count--;
    return dequeuedValue;
  }

  public peek(): T | undefined {
    return this.front ? this.front.value : undefined;
  }

  public isEmpty(): boolean {
    return this.count === 0;
  }

  public size(): number {
    return this.count;
  }

  public dequeueAll(): T[] {
    const dequeuedValues: T[] = [];

    while (this.front !== null) {
      const dequeuedValue = this.dequeue();
      if (dequeuedValue !== undefined) {
        dequeuedValues.push(dequeuedValue);
      }
    }

    return dequeuedValues;
  }

  public clear(): void {
    this.front = null;
    this.rear = null;
    this.count = 0;
  }
}
