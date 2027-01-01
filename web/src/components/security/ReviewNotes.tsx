// The notes that reviews with AI are given as known facts (docs/contracts/security-review.md §6, D-173).
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { deleteSecurityReviewNote, securityReviewNotesQuery, type SecurityReviewNote } from "@/api/security-review";
import { Section } from "@/components/alerts/fields";
import { ConfirmAction } from "@/components/fleet/ConfirmAction";
import { DateTimeText, FormError } from "@/components/settings/common";
import { ErrorState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { OutsideText, SecurityWrite } from "./parts";
import { ReviewNoteForm } from "./ReviewNoteForm";

export function NoteScope({ note }: { note: SecurityReviewNote }) {
  const { t } = useTranslation();
  const value = note.host_name || note.scope_value;
  return (
    <Badge variant="outline" className="max-w-full">
      <span className="[overflow-wrap:anywhere]">{value ? `${t(`security.review.notes.scopes.${note.scope}`)}: ${value}` : t(`security.review.notes.scopes.${note.scope}`)}</span>
    </Badge>
  );
}

export function ReviewNotes() {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const q = useQuery(securityReviewNotesQuery());
  const [open, setOpen] = useState(""); // the note that is changed, or "new"
  const remove = useMutation({ mutationFn: deleteSecurityReviewNote, onSuccess: () => void queryClient.invalidateQueries({ queryKey: securityReviewNotesQuery().queryKey }) });
  const close = () => setOpen("");
  return (
    <Section title={t("security.review.notes.title")} description={t("security.review.notes.description")}>
      {q.isError && <ErrorState error={q.error} onRetry={() => void q.refetch()} />}
      {q.data?.notes.length === 0 && open !== "new" && <p className="text-sm text-muted-foreground">{t("security.review.notes.empty")}</p>}
      <ul className="flex flex-col gap-3" data-testid="review-notes">
        {q.data?.notes.map((n) => (
          <li key={n.id} className="flex min-w-0 flex-col gap-1 border-l-2 pl-3">
            {open === n.id ? (
              <ReviewNoteForm id={n.id} initial={{ scope: n.scope, scope_value: n.scope_value, text: n.text, suggested: n.suggested }} onDone={close} />
            ) : (
              <>
                <OutsideText>{n.text}</OutsideText>
                <div className="flex min-w-0 flex-wrap items-center gap-2 text-xs text-muted-foreground">
                  <NoteScope note={n} />
                  {n.suggested && <Badge variant="secondary">{t("security.review.notes.suggested")}</Badge>}
                  <span>
                    {n.created_by_email} <DateTimeText value={n.updated_at} />
                  </span>
                  <SecurityWrite>
                    <Button type="button" size="sm" variant="ghost" onClick={() => setOpen(n.id)}>
                      {t("security.review.notes.edit")}
                    </Button>
                  </SecurityWrite>
                  <SecurityWrite>
                    <ConfirmAction label={t("security.review.notes.delete")} confirmLabel={t("security.review.notes.confirmDelete")} destructive pending={remove.isPending} onConfirm={() => remove.mutate(n.id)} />
                  </SecurityWrite>
                </div>
              </>
            )}
          </li>
        ))}
      </ul>
      <FormError error={remove.error} />
      {open === "new" ? (
        <ReviewNoteForm initial={{ scope: "organization", scope_value: "", text: "" }} onDone={close} />
      ) : (
        <div>
          <SecurityWrite>
            <Button type="button" size="sm" variant="outline" onClick={() => setOpen("new")}>
              {t("security.review.notes.add")}
            </Button>
          </SecurityWrite>
        </div>
      )}
    </Section>
  );
}
