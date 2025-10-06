export class Event<T> {
  protected listeners: Array<(e: T) => void> = [];

  subscribe(cb: (m: T) => void) {
    this.listeners.push(cb);
  }

  unsubscribe(cb: (m: T) => void) {
    this.listeners = this.listeners.filter((listener) => listener !== cb);
  }

  emit(event: T) {
    for (const listener of this.listeners) {
      listener(event);
    }
  }
}

export default Event;
