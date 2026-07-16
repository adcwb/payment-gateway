import { Button } from "./Button";

// Standard Drawer footer for a Create/Edit form: renders in the Drawer's
// `footer` slot (outside the scrollable body) but still submits the
// <form> inside it via the HTML `form="id"` attribute, so form state
// never has to be lifted up a level just to place its submit button.
export function DrawerFormFooter({
  formId,
  busy,
  onCancel,
  submitLabel,
  cancelLabel,
}: {
  formId: string;
  busy: boolean;
  onCancel: () => void;
  submitLabel: string;
  cancelLabel: string;
}) {
  return (
    <>
      <Button form={formId} variant="primary" type="submit" loading={busy}>
        {submitLabel}
      </Button>
      <Button type="button" onClick={onCancel}>
        {cancelLabel}
      </Button>
    </>
  );
}
