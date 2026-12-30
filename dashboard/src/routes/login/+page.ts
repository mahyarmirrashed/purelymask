import { isLoggedIn } from "#lib/auth.js";
import { httpStatus } from "#lib/status.js";
import { resolve } from "$app/paths";
import type { PageLoad } from "./$types";
import { redirect } from "@sveltejs/kit";

export const load: PageLoad = () => {
  if (isLoggedIn()) {
    redirect(httpStatus.temporaryRedirect, resolve("/(app)"));
  }
};
