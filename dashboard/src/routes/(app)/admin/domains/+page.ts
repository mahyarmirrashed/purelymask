import { listAllDomains, listDomains } from "#lib/api.js";
import { httpStatus } from "#lib/status.js";
import { resolve } from "$app/paths";
import type { PageLoad } from "./$types";
import { redirect } from "@sveltejs/kit";

export const load: PageLoad = async ({ parent }) => {
  const { me } = await parent();
  if (me.role !== "admin") {
    redirect(httpStatus.temporaryRedirect, resolve("/(app)"));
  }

  const [approvedDomains, allDomains] = await Promise.all([
    listDomains(),
    listAllDomains(),
  ]);

  const unapprovedDomains = allDomains.filter(
    (domain) => !approvedDomains.includes(domain.toLowerCase()),
  );

  return { approvedDomains, unapprovedDomains };
};
