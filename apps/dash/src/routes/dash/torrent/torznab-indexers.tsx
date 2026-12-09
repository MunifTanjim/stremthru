import { createFileRoute } from "@tanstack/react-router";
import { ColumnDef, createColumnHelper } from "@tanstack/react-table";
import {
  CheckCircle,
  ChevronRight,
  MinusCircle,
  Pencil,
  Plus,
  Power,
  RefreshCwIcon,
  Trash2,
  XCircle,
} from "lucide-react";
import { DateTime } from "luxon";
import { useEffect, useMemo, useState } from "react";
import { toast } from "sonner";

import {
  useRateLimitConfig,
  useRateLimitConfigs,
} from "@/api/ratelimit-config";
import {
  TorznabIndexer,
  TorznabIndexerSettings,
  useTorznabIndexerMutation,
  useTorznabIndexers,
} from "@/api/vault-torznab-indexer";
import { DataTable } from "@/components/data-table";
import { useDataTable } from "@/components/data-table/use-data-table";
import { Form } from "@/components/form/Form";
import { useAppForm } from "@/components/form/hook";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/components/ui/collapsible";
import { ScrollArea } from "@/components/ui/scroll-area";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet";
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { APIError } from "@/lib/api";

declare module "@/components/data-table" {
  export interface DataTableMetaCtx {
    TorznabIndexer: {
      onEdit: (item: TorznabIndexer) => void;
      removeIndexer: ReturnType<typeof useTorznabIndexerMutation>["remove"];
      testIndexer: ReturnType<typeof useTorznabIndexerMutation>["test"];
      toggleIndexer: ReturnType<typeof useTorznabIndexerMutation>["toggle"];
    };
  }

  export interface DataTableMetaCtxKey {
    TorznabIndexer: TorznabIndexer;
  }
}

const col = createColumnHelper<TorznabIndexer>();

function RateLimitConfigName({ id }: { id: null | string }) {
  const conf = useRateLimitConfig(id);
  return conf ? conf.name : "-";
}

const columns: ColumnDef<TorznabIndexer>[] = [
  col.accessor("type", {
    header: "Type",
  }),
  col.accessor("name", {
    header: "Name",
  }),
  col.accessor("url", {
    cell: ({ getValue }) => {
      const url = getValue();
      return <span className="max-w-md truncate font-mono text-xs">{url}</span>;
    },
    header: "URL",
  }),
  col.accessor("rate_limit_config_id", {
    cell: ({ getValue }) => {
      return <RateLimitConfigName id={getValue()} />;
    },
    header: "Rate Limit",
  }),
  col.accessor("scrape_feed", {
    cell: ({ getValue }) => (getValue() ? "Every 10 min" : "-"),
    header: "Scrape Feed",
  }),
  col.accessor("disabled", {
    cell: ({ getValue, row }) => {
      const disabled = getValue();
      if (disabled && row.original.feed_only) {
        return (
          <span className="flex items-center gap-1 text-yellow-500">
            <MinusCircle className="size-4" />
            Feed Only
          </span>
        );
      }
      return disabled ? (
        <span className="flex items-center gap-1 text-red-500">
          <XCircle className="size-4" />
          Disabled
        </span>
      ) : (
        <span className="flex items-center gap-1 text-green-500">
          <CheckCircle className="size-4" />
          Enabled
        </span>
      );
    },
    header: "Status",
  }),
  col.accessor("updated_at", {
    cell: ({ getValue }) => {
      const date = DateTime.fromISO(getValue());
      return date.toLocaleString(DateTime.DATETIME_MED);
    },
    header: "Updated At",
  }),
  col.display({
    cell: (c) => {
      const { onEdit, removeIndexer, testIndexer, toggleIndexer } =
        c.table.options.meta!.ctx;
      const item = c.row.original;
      return (
        <div className="flex gap-1">
          <Tooltip>
            <TooltipTrigger asChild>
              <Button
                disabled={toggleIndexer.isPending}
                onClick={() => {
                  toast.promise(toggleIndexer.mutateAsync(item.id), {
                    error(err: APIError) {
                      console.error(err);
                      return {
                        closeButton: true,
                        message: err.message,
                      };
                    },
                    loading: !item.disabled
                      ? "Switching to feed scraping only..."
                      : item.feed_only
                        ? "Disabling..."
                        : "Activating...",
                    success: {
                      closeButton: true,
                      message: !item.disabled
                        ? "Feed scraping only"
                        : item.feed_only
                          ? "Disabled successfully!"
                          : "Activated successfully!",
                    },
                  });
                }}
                size="icon-sm"
                variant="ghost"
              >
                <Power
                  className={
                    item.disabled
                      ? item.feed_only
                        ? "text-yellow-500"
                        : "text-red-500"
                      : "text-green-500"
                  }
                />
              </Button>
            </TooltipTrigger>
            <TooltipContent>
              {!item.disabled
                ? "Active. Click for feed scraping only"
                : item.feed_only
                  ? "Feed scraping only: searches feed titles, ignores requests. Click to disable"
                  : "Disabled. Click to activate"}
            </TooltipContent>
          </Tooltip>
          <Tooltip>
            <TooltipTrigger asChild>
              <Button
                disabled={testIndexer.isPending}
                onClick={() => {
                  toast.promise(testIndexer.mutateAsync(item.id), {
                    error(err: APIError) {
                      console.error(err);
                      return {
                        closeButton: true,
                        message: err.message,
                      };
                    },
                    loading: "Testing connection...",
                    success: {
                      closeButton: true,
                      message: "Connection test successful!",
                    },
                  });
                }}
                size="icon-sm"
                variant="ghost"
              >
                <RefreshCwIcon />
              </Button>
            </TooltipTrigger>
            <TooltipContent>Test Connection</TooltipContent>
          </Tooltip>
          <Tooltip>
            <TooltipTrigger asChild>
              <Button
                onClick={() => onEdit(item)}
                size="icon-sm"
                variant="ghost"
              >
                <Pencil />
              </Button>
            </TooltipTrigger>
            <TooltipContent>Edit</TooltipContent>
          </Tooltip>
          <AlertDialog>
            <AlertDialogTrigger asChild>
              <Button size="icon-sm" variant="ghost">
                <Trash2 className="text-destructive" />
              </Button>
            </AlertDialogTrigger>
            <AlertDialogContent>
              <AlertDialogHeader>
                <AlertDialogTitle>Delete Torznab Indexer?</AlertDialogTitle>
                <AlertDialogDescription>
                  This will permanently delete the Torznab indexer{" "}
                  <strong>{item.name}</strong>. This action cannot be undone.
                </AlertDialogDescription>
              </AlertDialogHeader>
              <AlertDialogFooter>
                <AlertDialogCancel>Cancel</AlertDialogCancel>
                <AlertDialogAction asChild>
                  <Button
                    disabled={removeIndexer.isPending}
                    onClick={() => {
                      toast.promise(
                        removeIndexer.mutateAsync({ id: item.id }),
                        {
                          error(err: APIError) {
                            console.error(err);
                            return {
                              closeButton: true,
                              message: err.message,
                            };
                          },
                          loading: "Deleting...",
                          success: {
                            closeButton: true,
                            message: "Deleted successfully!",
                          },
                        },
                      );
                    }}
                    variant="destructive"
                  >
                    Delete
                  </Button>
                </AlertDialogAction>
              </AlertDialogFooter>
            </AlertDialogContent>
          </AlertDialog>
        </div>
      );
    },
    header: "",
    id: "actions",
  }),
];

function TorznabIndexerFormSheet({
  editItem,
  setEditItem,
}: {
  editItem: null | TorznabIndexer;
  setEditItem: (item: null | TorznabIndexer) => void;
}) {
  const [isOpen, setIsOpen] = useState(false);
  const [advancedOpen, setAdvancedOpen] = useState(false);
  const rateLimitConfigs = useRateLimitConfigs();
  const rateLimitConfigOptions = useMemo(() => {
    return (rateLimitConfigs.data ?? [])?.map((config) => ({
      label: config.name,
      value: config.id,
    }));
  }, [rateLimitConfigs.data]);

  useEffect(() => {
    if (editItem) {
      setIsOpen(true);
    }
  }, [editItem]);

  const { create, update } = useTorznabIndexerMutation();

  const defaultValues = useMemo(
    () => ({
      api_key: "",
      name: editItem?.name ?? "",
      only_anime: editItem?.only_anime ?? false,
      rate_limit_config_id: editItem?.rate_limit_config_id ?? "",
      scrape_feed: editItem?.scrape_feed ?? false,
      search_mode: editItem?.search_mode ?? "auto",
      settings_auto_pages: editItem?.settings?.auto_pages ?? false,
      settings_limit: String(editItem?.settings?.limit || ""),
      settings_max_pages: String(editItem?.settings?.max_pages || ""),
      settings_pagination: editItem?.settings?.pagination ?? false,
      type: editItem?.type ?? "jackett",
      url: editItem?.url ?? "",
    }),
    [
      editItem?.name,
      editItem?.only_anime,
      editItem?.scrape_feed,
      editItem?.rate_limit_config_id,
      editItem?.search_mode,
      editItem?.settings,
      editItem?.type,
      editItem?.url,
    ],
  );

  const form = useAppForm({
    defaultValues,
    onSubmit: async ({ value }) => {
      if (editItem) {
        await update.mutateAsync({
          api_key: value.api_key,
          id: editItem.id,
          name: value.name,
          only_anime: value.only_anime,
          rate_limit_config_id: value.rate_limit_config_id || null,
          scrape_feed: value.scrape_feed,
          search_mode: value.search_mode,
          settings: toSettings(value),
        });
        toast.success("Updated successfully!");
      } else {
        await create.mutateAsync({
          api_key: value.api_key,
          name: value.name,
          only_anime: value.only_anime,
          rate_limit_config_id: value.rate_limit_config_id || null,
          scrape_feed: value.scrape_feed,
          search_mode: value.search_mode,
          settings: toSettings(value),
          type: value.type,
          url: value.url,
        });
        toast.success("Created successfully!");
      }
      setIsOpen(false);
    },
  });

  useEffect(() => {
    form.reset(defaultValues);
  }, [defaultValues, form]);

  return (
    <Sheet onOpenChange={setIsOpen} open={isOpen}>
      <SheetTrigger asChild>
        <Button
          onClick={() => {
            setEditItem(null);
          }}
          size="sm"
        >
          <Plus className="mr-2 size-4" />
          Add Indexer
        </Button>
      </SheetTrigger>
      <SheetContent asChild>
        <Form form={form}>
          <SheetHeader>
            <SheetTitle>{editItem ? "Edit" : "Add"} Torznab Indexer</SheetTitle>
            <SheetDescription>
              {editItem
                ? "Update the API key for this Torznab indexer."
                : "Add a Jackett indexer. The API key will be encrypted before storage."}
            </SheetDescription>
          </SheetHeader>

          <ScrollArea className="overflow-hidden">
            <div className="flex flex-col gap-4 px-4">
              <form.AppField name="type">
                {(field) => (
                  <field.Select
                    disabled={Boolean(editItem)}
                    label="Type"
                    options={[
                      { label: "Generic", value: "generic" },
                      { label: "Jackett", value: "jackett" },
                    ]}
                    required
                  />
                )}
              </form.AppField>
              <form.AppField name="name">
                {(field) => <field.Input label="Name" type="text" />}
              </form.AppField>
              <form.AppField name="url">
                {(field) => (
                  <field.Input
                    disabled={Boolean(editItem)}
                    label="Torznab URL"
                    required
                  />
                )}
              </form.AppField>
              <form.AppField name="api_key">
                {(field) => <field.Input label="API Key" type="password" />}
              </form.AppField>
              <form.AppField name="rate_limit_config_id">
                {(field) => (
                  <field.Select
                    label="Rate Limit Config"
                    options={rateLimitConfigOptions}
                  />
                )}
              </form.AppField>
              <form.AppField name="search_mode">
                {(field) => (
                  <field.Select
                    label="Search Mode"
                    options={[
                      { label: "Auto", value: "auto" },
                      { label: "Query", value: "query" },
                    ]}
                    required
                  />
                )}
              </form.AppField>
              <form.AppField name="only_anime">
                {(field) => <field.Checkbox label="Only Anime" />}
              </form.AppField>
              <form.AppField name="scrape_feed">
                {(field) => (
                  <field.Checkbox label="Scrape Feed (every 10 minutes)" />
                )}
              </form.AppField>
              <Collapsible onOpenChange={setAdvancedOpen} open={advancedOpen}>
                <CollapsibleTrigger className="flex w-full cursor-pointer items-center gap-2 text-sm font-medium">
                  <ChevronRight
                    className={`size-4 transition-transform duration-200 ${advancedOpen ? "rotate-90" : ""}`}
                  />
                  Advanced Settings
                </CollapsibleTrigger>
                <CollapsibleContent className="flex flex-col gap-4 pt-4">
                  <p className="text-muted-foreground text-xs">
                    Used by background sync and feed scraping. Leave a field
                    blank for the default.
                  </p>
                  <form.AppField name="settings_limit">
                    {(field) => (
                      <field.Input
                        label="Limit (blank: indexer's own)"
                        max={1000}
                        min={0}
                        type="number"
                      />
                    )}
                  </form.AppField>
                  <form.AppField name="settings_pagination">
                    {(field) => (
                      <field.Checkbox label="Pagination (fetch more pages with offset)" />
                    )}
                  </form.AppField>
                  <form.AppField name="settings_auto_pages">
                    {(field) => (
                      <form.Subscribe
                        selector={(o) => o.values.settings_pagination}
                      >
                        {(pagination) => (
                          <field.Checkbox
                            disabled={!pagination}
                            label="Auto Max Pages (until a page is empty or brings nothing new)"
                          />
                        )}
                      </form.Subscribe>
                    )}
                  </form.AppField>
                  <form.AppField name="settings_max_pages">
                    {(field) => (
                      <form.Subscribe
                        selector={(o) =>
                          o.values.settings_pagination &&
                          !o.values.settings_auto_pages
                        }
                      >
                        {(enabled) => (
                          <field.Input
                            disabled={!enabled}
                            label="Max Pages (default: 3)"
                            max={10}
                            min={0}
                            type="number"
                          />
                        )}
                      </form.Subscribe>
                    )}
                  </form.AppField>
                </CollapsibleContent>
              </Collapsible>
            </div>
          </ScrollArea>

          <SheetFooter>
            <form.SubmitButton className="w-full">
              {editItem ? "Update" : "Add"} Torznab Indexer
            </form.SubmitButton>
          </SheetFooter>
        </Form>
      </SheetContent>
    </Sheet>
  );
}

function toSettings(value: {
  settings_auto_pages: boolean;
  settings_limit: string;
  settings_max_pages: string;
  settings_pagination: boolean;
}): TorznabIndexerSettings {
  return {
    auto_pages: value.settings_pagination && value.settings_auto_pages,
    limit: Number(value.settings_limit) || 0,
    max_pages: Number(value.settings_max_pages) || 0,
    pagination: value.settings_pagination,
  };
}

export const Route = createFileRoute("/dash/torrent/torznab-indexers")({
  component: RouteComponent,
  staticData: {
    crumb: "Indexers",
  },
});

function RouteComponent() {
  const torznabIndexers = useTorznabIndexers();
  const {
    remove: removeIndexer,
    test: testIndexer,
    toggle: toggleIndexer,
  } = useTorznabIndexerMutation();

  const [editItem, setEditItem] = useState<null | TorznabIndexer>(null);

  const handleEdit = (item: TorznabIndexer) => {
    setEditItem(item);
  };

  const table = useDataTable({
    columns,
    data: torznabIndexers.data ?? [],
    initialState: {
      columnPinning: { left: ["name"], right: ["actions"] },
    },
    meta: {
      ctx: {
        onEdit: handleEdit,
        removeIndexer,
        testIndexer,
        toggleIndexer,
      },
    },
  });

  return (
    <div className="flex flex-col gap-6">
      <div className="flex items-center justify-between">
        <h2 className="text-lg font-semibold">Torznab Indexers</h2>
        <TorznabIndexerFormSheet
          editItem={editItem}
          setEditItem={setEditItem}
        />
      </div>

      {torznabIndexers.isLoading ? (
        <div className="text-muted-foreground text-sm">Loading...</div>
      ) : torznabIndexers.isError ? (
        <div className="text-sm text-red-600">
          Error loading Torznab indexers
        </div>
      ) : (
        <DataTable table={table} />
      )}
    </div>
  );
}
