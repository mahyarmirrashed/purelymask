import { getMe } from "#lib/api.js";
import { LoginRequiredError } from "#lib/auth.js";
import { httpStatus } from "#lib/status.js";
import { resolve } from "$app/paths";
import type { LayoutLoad } from "./$types";
import { redirect } from "@sveltejs/kit";

export const load: LayoutLoad = async () => {
  try {
    return { me: await getMe() };
  } catch (error) {
    if (error instanceof LoginRequiredError) {
      redirect(httpStatus.temporaryRedirect, resolve("/login"));
    }

    throw error;
  }
};
