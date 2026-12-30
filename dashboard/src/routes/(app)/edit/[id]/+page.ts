import { getAlias, RequestError } from "#lib/api.js";
import { httpStatus } from "#lib/status.js";
import type { Alias } from "#lib/types.js";
import type { PageLoad } from "./$types";
import { error } from "@sveltejs/kit";

export const load: PageLoad = async ({ params }) => {
  const id = Number(params.id);
  if (!Number.isInteger(id) || id < 1) {
    error(httpStatus.notFound, "not found");
  }

  let alias: Alias;

  try {
    alias = await getAlias(id);
  } catch (caught) {
    if (caught instanceof RequestError) {
      error(caught.status, caught.message);
    }

    throw caught;
  }

  if (alias.state === "deleted") {
    error(httpStatus.notFound, "not found");
  }

  return { alias };
};
