import { useMutation, useQuery } from "@tanstack/react-query";

import { api } from "@/lib/api";

export type TorznabIndexer = {
  created_at: string;
  disabled: boolean;
  feed_only: boolean;
  id: number;
  name: string;
  only_anime: boolean;
  rate_limit_config_id: null | string;
  scrape_feed: boolean;
  search_mode: TorznabIndexerSearchMode;
  settings: TorznabIndexerSettings;
  type: TorznabIndexerType;
  updated_at: string;
  url: string;
};

export type TorznabIndexerSettings = {
  auto_pages?: boolean;
  limit?: number;
  max_pages?: number;
  pagination?: boolean;
};

type CreateTorznabIndexerParams = {
  api_key: string;
  name: string;
  only_anime?: boolean;
  rate_limit_config_id: null | string;
  scrape_feed?: boolean;
  search_mode?: TorznabIndexerSearchMode;
  settings?: TorznabIndexerSettings;
  type?: TorznabIndexerType;
  url: string;
};

type TorznabIndexerSearchMode = "auto" | "query";
type TorznabIndexerType = "generic" | "jackett";

type UpdateTorznabIndexerParams = {
  api_key?: string;
  name?: string;
  only_anime?: boolean;
  rate_limit_config_id: null | string;
  scrape_feed?: boolean;
  search_mode?: TorznabIndexerSearchMode;
  settings?: TorznabIndexerSettings;
};

export function useTorznabIndexerMutation() {
  const create = useMutation({
    mutationFn: createTorznabIndexer,
    onSuccess: async (_, __, ___, ctx) => {
      await ctx.client.invalidateQueries({
        queryKey: ["/vault/torznab/indexers"],
      });
    },
  });

  const update = useMutation({
    mutationFn: async ({
      id,
      ...params
    }: UpdateTorznabIndexerParams & { id: number }) => {
      return updateTorznabIndexer(id, params);
    },
    onSuccess: async (data, __, ___, ctx) => {
      ctx.client.setQueryData<TorznabIndexer[]>(
        ["/vault/torznab/indexers"],
        (items) => items?.map((item) => (item.id == data.id ? data : item)),
      );
    },
  });

  const remove = useMutation({
    mutationFn: async ({ id }: { id: number }) => {
      return deleteTorznabIndexer(id);
    },
    onSuccess: async (_, { id }, __, ctx) => {
      ctx.client.setQueryData<TorznabIndexer[]>(
        ["/vault/torznab/indexers"],
        (list) => list?.filter((item) => item.id !== id),
      );
    },
  });

  const test = useMutation({
    mutationFn: testTorznabIndexer,
  });

  const toggle = useMutation({
    mutationFn: toggleTorznabIndexer,
    onSuccess: async (data, _, __, ctx) => {
      ctx.client.setQueryData<TorznabIndexer[]>(
        ["/vault/torznab/indexers"],
        (items) => items?.map((item) => (item.id == data.id ? data : item)),
      );
    },
  });

  return { create, remove, test, toggle, update };
}

export function useTorznabIndexers() {
  return useQuery({
    queryFn: getTorznabIndexers,
    queryKey: ["/vault/torznab/indexers"],
  });
}

async function createTorznabIndexer(params: CreateTorznabIndexerParams) {
  const { data } = await api<TorznabIndexer>(`POST /vault/torznab/indexers`, {
    body: params,
  });
  return data;
}

async function deleteTorznabIndexer(id: number) {
  await api(`DELETE /vault/torznab/indexers/${id}`);
}

async function getTorznabIndexers() {
  const { data } = await api<TorznabIndexer[]>(`/vault/torznab/indexers`);
  return data;
}

async function testTorznabIndexer(id: number) {
  const { data } = await api<TorznabIndexer>(
    `POST /vault/torznab/indexers/${id}/test`,
  );
  return data;
}

async function toggleTorznabIndexer(id: number) {
  const { data } = await api<TorznabIndexer>(
    `POST /vault/torznab/indexers/${id}/toggle`,
  );
  return data;
}

async function updateTorznabIndexer(
  id: number,
  params: UpdateTorznabIndexerParams,
) {
  const { data } = await api<TorznabIndexer>(
    `PATCH /vault/torznab/indexers/${id}`,
    { body: params },
  );
  return data;
}
