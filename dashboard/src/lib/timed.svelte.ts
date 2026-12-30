export class Timed<T> {
  value = $state<T>();
  #milliseconds: number;
  #timer: ReturnType<typeof setTimeout> | undefined;

  constructor(milliseconds: number) {
    this.#milliseconds = milliseconds;
  }

  clear() {
    clearTimeout(this.#timer);
    this.value = undefined;
  }

  set(value: T) {
    this.clear();
    this.value = value;
    this.#timer = setTimeout(() => this.clear(), this.#milliseconds);
  }
}
