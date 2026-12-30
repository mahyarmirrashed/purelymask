import { listDomains } from "#lib/api.js";
import type { PageLoad } from "./$types";

export const load: PageLoad = async () => {
  return { domains: await listDomains() };
};
