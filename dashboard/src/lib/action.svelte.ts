import { goto, refreshAll } from "$app/navigation";
import { resolve } from "$app/paths";
import { LoginRequiredError } from "./auth";
import { toast } from "svelte-sonner";

export class Action {
  busy = $state(false);
  error = $state("");

  change(update: () => Promise<unknown>, message?: string) {
    return this.run(async () => {
      await update();
      await refreshAll();

      if (message) {
        toast.success(message);
      }
    });
  }

  async run<Result>(work: () => Promise<Result>): Promise<Result | undefined> {
    this.busy = true;
    this.error = "";

    try {
      return await work();
    } catch (caught) {
      if (caught instanceof LoginRequiredError) {
        await goto(resolve("/login"));
      } else {
        this.error = caught instanceof Error ? caught.message : String(caught);
      }
    } finally {
      this.busy = false;
    }

    return undefined;
  }
}
