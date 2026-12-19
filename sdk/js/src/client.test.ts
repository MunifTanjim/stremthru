import { StremThru } from "./client";

describe("StremThru", () => {
  it("can create instance", () => {
    new StremThru({ auth: "user:pass", baseUrl: "http://127.0.0.1:8080" });
  });
});

describe("StremThruStore.addMagnet", () => {
  function mockFetchResponse() {
    return new Response(
      JSON.stringify({
        data: {
          added_at: "2026-12-15T00:00:00.000Z",
          files: [],
          hash: "0123456789abcdef0123456789abcdef01234567",
          id: "0123456789abcdef0123456789abcdef01234567",
          magnet:
            "magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567",
          name: "Test",
          status: "queued",
        },
      }),
      { headers: { "content-type": "application/json" }, status: 200 },
    );
  }

  it("includes media in the request body when provided", async () => {
    const fetchMock = vi
      .spyOn(globalThis, "fetch")
      .mockResolvedValue(mockFetchResponse());
    const client = new StremThru({ baseUrl: "http://127.0.0.1:8080" });

    await client.store.addMagnet({
      magnet: "magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567",
      media: { episode: 2, imdbId: "tt1234567", season: 1, type: "series" },
    });

    expect(fetchMock).toHaveBeenCalledTimes(1);
    const [url, init] = fetchMock.mock.calls[0]!;
    expect(String(url)).toBe("http://127.0.0.1:8080/v0/store/magnets");
    expect(init?.method).toBe("POST");
    expect(JSON.parse(String(init?.body))).toEqual({
      magnet: "magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567",
      media: { episode: 2, imdbId: "tt1234567", season: 1, type: "series" },
    });
  });

  it("omits media from the request body when not provided", async () => {
    const fetchMock = vi
      .spyOn(globalThis, "fetch")
      .mockResolvedValue(mockFetchResponse());
    const client = new StremThru({ baseUrl: "http://127.0.0.1:8080" });

    await client.store.addMagnet({
      magnet: "magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567",
    });

    expect(fetchMock).toHaveBeenCalledTimes(1);
    const [url, init] = fetchMock.mock.calls[0]!;
    expect(String(url)).toBe("http://127.0.0.1:8080/v0/store/magnets");
    expect(init?.method).toBe("POST");
    expect(JSON.parse(String(init?.body))).toEqual({
      magnet: "magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567",
    });
  });
});
