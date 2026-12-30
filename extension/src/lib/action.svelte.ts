export class Action {
  busy = $state(false);
  error = $state("");
  #onFailure: () => Promise<void>;

  constructor(onFailure: () => Promise<void>) {
    this.#onFailure = onFailure;
  }

  async run<Result>(work: () => Promise<Result>): Promise<Result | undefined> {
    this.busy = true;
    this.error = "";

    try {
      return await work();
    } catch (caught) {
      this.error = caught instanceof Error ? caught.message : String(caught);
      await this.#onFailure();
    } finally {
      this.busy = false;
    }

    return undefined;
  }
}
