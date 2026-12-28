"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { FootprintsIcon } from "lucide-react";
import { toast } from "sonner";

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { t } from "@/i18n";
import { api } from "@/lib/api";
import { refreshQueries } from "@/lib/query/client";
import { queryKeys } from "@/lib/query/keys";
import type { FootprintName } from "@/lib/types";

const modes: { value: FootprintName; label: string; description: string }[] = [
  {
    value: "leave",
    label: t("Leave traces"),
    description: t(
      "Default: adds no rule to the prompts. Agents may leave files, accounts and other changes on a target when a test needs them.",
    ),
  },
  {
    value: "clean",
    label: t("Clean (no traces)"),
    description: t(
      "Adds a rule to planner, worker and chat prompts: remove every artifact the run creates on a target and restore every value it changes, then verify and record the cleanup. Existing target data, accounts and logs must not be changed. Prompt guidance, not an enforced block. Traffic capture and evidence recording continue as usual.",
    ),
  },
];

// FootprintCard sets whether agents may leave traces on tested systems.
export function FootprintCard() {
  const queryClient = useQueryClient();
  const settings = useQuery({ queryKey: queryKeys.settings(), queryFn: api.settings });

  const save = useMutation({
    mutationFn: (value: FootprintName) => api.setSettings({ footprint: value }),
    onSuccess: (_, value) => {
      void refreshQueries(queryClient, { queryKey: queryKeys.settings(), refetchType: "none" });
      toast.success(
        t("Target footprint set to {mode}", { mode: modes.find((m) => m.value === value)?.label ?? value }),
      );
      return settings.refetch();
    },
    onError: (e) => toast.error(t("Save failed: {error}", { error: e.message })),
  });
  const saving = save.isPending;
  const loading = settings.isFetching;
  const ready = !loading && settings.isSuccess;
  const current = modes.find((m) => m.value === settings.data?.footprint);

  return (
    <Card className="mb-4 break-inside-avoid md:mb-6">
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-base">
          <FootprintsIcon className="size-4" />
          {t("Target footprint")}
        </CardTitle>
        <CardDescription>
          {t(
            "Controls whether agents may leave traces on the systems they test. Clean asks the model to remove what the run creates and restore what it changes on a target. This setting takes precedence over ARTEX_FOOTPRINT and applies to the next prompt.",
          )}
        </CardDescription>
      </CardHeader>
      <CardContent className="flex flex-col gap-3">
        <div className="flex items-center justify-between gap-4">
          <Label htmlFor="target-footprint" className="text-sm font-normal text-muted-foreground">
            {t("Mode")}
          </Label>
          <Select
            value={settings.data?.footprint ?? ""}
            disabled={!ready || saving}
            onValueChange={(v) => save.mutate(v as FootprintName)}
          >
            <SelectTrigger id="target-footprint" className="w-48 shrink-0">
              <SelectValue placeholder={loading ? t("Loading…") : t("Target footprint unavailable")} />
            </SelectTrigger>
            <SelectContent>
              {modes.map((m) => (
                <SelectItem key={m.value} value={m.value}>
                  {m.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        {settings.isError && (
          <p className="text-destructive text-xs" role="alert">
            {t("Failed to load the target footprint: {error}", { error: settings.error.message })}
          </p>
        )}
        {current && <p className="text-muted-foreground text-xs">{current.description}</p>}
      </CardContent>
    </Card>
  );
}
