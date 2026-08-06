import { type NextRequest, NextResponse } from "next/server";

export async function GET(request: NextRequest) {
  const name = request.nextUrl.searchParams.get("name") ?? "";
  const query = name ? `?name=${encodeURIComponent(name)}` : "";
  const backendUrl = process.env.BACKEND_URL ?? "http://127.0.0.1:3000";

  const response = await fetch(`${backendUrl}/greet${query}`);

  if (!response.ok) {
    return NextResponse.json(
      { message: "Something went wrong." },
      { status: response.status },
    );
  }

  const message = await response.text();
  return NextResponse.json({ message });
}
