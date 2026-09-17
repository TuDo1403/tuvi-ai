import { NextRequest } from "next/server";
import { auth } from "@clerk/nextjs/server";

import { isClerkConfigured } from "@/lib/clerk-config";

export const dynamic = "force-dynamic";
export const runtime = "nodejs";

const DEFAULT_INTERNAL_API_URL = "http://api:8081";

const HOP_BY_HOP_HEADERS = new Set([
  "connection",
  "content-encoding",
  "content-length",
  "keep-alive",
  "proxy-authenticate",
  "proxy-authorization",
  "te",
  "trailer",
  "transfer-encoding",
  "upgrade",
]);

type RouteContext = {
  params: Promise<{ path?: string[] }>;
};

export function GET(request: NextRequest, context: RouteContext) {
  return proxyAPI(request, context);
}

export function POST(request: NextRequest, context: RouteContext) {
  return proxyAPI(request, context);
}

export function PUT(request: NextRequest, context: RouteContext) {
  return proxyAPI(request, context);
}

export function PATCH(request: NextRequest, context: RouteContext) {
  return proxyAPI(request, context);
}

export function DELETE(request: NextRequest, context: RouteContext) {
  return proxyAPI(request, context);
}

export function OPTIONS(request: NextRequest, context: RouteContext) {
  return proxyAPI(request, context);
}

async function proxyAPI(request: NextRequest, context: RouteContext): Promise<Response> {
  const { path = [] } = await context.params;
  if (path.length === 0) {
    return new Response("missing backend path", { status: 404 });
  }
  const userId = await authenticatedUserID(request.method);
  if (userId === null) {
    return Response.json(
      { error: { code: "unauthorized", message: "sign in to use the TuVi API" } },
      { status: 401 },
    );
  }

  const requestURL = new URL(request.url);
  const upstreamBase = (process.env.TUVI_API_INTERNAL_URL ?? DEFAULT_INTERNAL_API_URL).replace(
    /\/$/,
    "",
  );
  const upstreamURL = new URL(
    `/${path.map(encodeURIComponent).join("/")}${requestURL.search}`,
    upstreamBase,
  );

  const headers = forwardedHeaders(request.headers);
  const token = process.env.TUVI_INTERNAL_API_TOKEN?.trim();
  if (token) {
    headers.set("X-Tuvi-Internal-Token", token);
  }
  headers.delete("X-Tuvi-User-ID");
  if (userId) {
    headers.set("X-Tuvi-User-ID", userId);
  }

  const body = await requestBody(request);
  const upstream = await fetch(upstreamURL, {
    method: request.method,
    headers,
    body,
    cache: "no-store",
    redirect: "manual",
  });

  return new Response(upstream.body, {
    status: upstream.status,
    statusText: upstream.statusText,
    headers: responseHeaders(upstream.headers),
  });
}

async function authenticatedUserID(method: string): Promise<string | null> {
  if (!isClerkConfigured || method === "OPTIONS") return "";
  const { isAuthenticated, userId } = await auth();
  return isAuthenticated && userId ? userId : null;
}

function forwardedHeaders(source: Headers): Headers {
  const headers = new Headers(source);
  for (const header of HOP_BY_HOP_HEADERS) {
    headers.delete(header);
  }
  headers.delete("host");
  return headers;
}

function responseHeaders(source: Headers): Headers {
  const headers = new Headers(source);
  for (const header of HOP_BY_HOP_HEADERS) {
    headers.delete(header);
  }
  return headers;
}

async function requestBody(request: NextRequest): Promise<ArrayBuffer | undefined> {
  if (request.method === "GET" || request.method === "HEAD") {
    return undefined;
  }
  const body = await request.arrayBuffer();
  return body.byteLength > 0 ? body : undefined;
}
