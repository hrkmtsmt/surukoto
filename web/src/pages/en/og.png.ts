import type { APIRoute } from "astro";
import { copy } from "../../i18n";
import { shareImage } from "../../share-image";

export const GET: APIRoute = async () => new Response(new Uint8Array(await shareImage(copy.en)));
