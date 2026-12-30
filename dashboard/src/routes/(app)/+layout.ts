import { getMe, RequestError } from "#lib/api.js";
import { LoginRequiredError } from "#lib/auth.js";
import { httpStatus } from "#lib/status.js";
import { resolve } from "$app/paths";
import type { LayoutLoad } from "./$types";
import { error, redirect } from "@sveltejs/kit";

export const load: LayoutLoad = async () => {
  try {
    return { me: await getMe() };
  } catch (caught) {
    if (caught instanceof LoginRequiredError) {
      redirect(httpStatus.temporaryRedirect, resolve("/login"));
    }

    if (caught instanceof RequestError) {
      error(caught.status, caught.message);
    }

    throw caught;
  }
};
