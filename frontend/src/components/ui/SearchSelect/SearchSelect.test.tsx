import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { SearchSelect } from "./SearchSelect";

const options = [
  { value: "PL", label: "Polska" },
  { value: "DE", label: "Niemcy" },
  { value: "FR", label: "Francja" },
  { value: "ES", label: "Hiszpania" },
];

const common = {
  options,
  placeholder: "Wybierz",
  searchLabel: "Szukaj",
  noResults: "Brak wyników",
};

function Single() {
  const [value, setValue] = useState("");
  return (
    <>
      <label htmlFor="pick">Kraj</label>
      <SearchSelect id="pick" {...common} value={value} onChange={setValue} />
    </>
  );
}

function Multiple() {
  const [value, setValue] = useState<string[]>([]);
  return (
    <>
      <label htmlFor="pick">Kraje</label>
      <SearchSelect
        id="pick"
        multiple
        {...common}
        value={value}
        onChange={setValue}
        countLabel={(n) => `Wybrano: ${n}`}
      />
    </>
  );
}

describe("SearchSelect", () => {
  it("is named by its label and shows the placeholder", () => {
    render(<Single />);
    expect(screen.getByLabelText("Kraj")).toHaveTextContent("Wybierz");
  });

  it("filters options by the search text", async () => {
    const u = userEvent.setup();
    render(<Single />);

    await u.click(screen.getByLabelText("Kraj"));
    expect(screen.getByLabelText("Szukaj")).toHaveFocus();
    await u.keyboard("nie");

    expect(screen.getByRole("button", { name: "Niemcy" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Polska" })).not.toBeInTheDocument();

    await u.clear(screen.getByLabelText("Szukaj"));
    await u.keyboard("xyz");
    expect(screen.getByText("Brak wyników")).toBeInTheDocument();
  });

  it("ignores accents and case when searching", async () => {
    const u = userEvent.setup();
    render(
      <SearchSelect
        id="pick"
        options={[
          { value: "HU", label: "Węgierski" },
          { value: "FR", label: "Français" },
          { value: "DE", label: "Niemiecki" },
        ]}
        placeholder="Wybierz"
        searchLabel="Szukaj"
        value=""
        onChange={() => {}}
      />,
    );

    await u.click(screen.getByRole("button", { name: "Wybierz" }));
    await u.keyboard("WEGIER");
    expect(screen.getByRole("button", { name: "Węgierski" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Niemiecki" })).not.toBeInTheDocument();

    await u.clear(screen.getByLabelText("Szukaj"));
    await u.keyboard("francais");
    expect(screen.getByRole("button", { name: "Français" })).toBeInTheDocument();
  });

  it("single: picks one option, closes and returns focus", async () => {
    const u = userEvent.setup();
    render(<Single />);

    await u.click(screen.getByLabelText("Kraj"));
    await u.click(screen.getByRole("button", { name: "Francja" }));

    const trigger = screen.getByLabelText("Kraj");
    expect(trigger).toHaveTextContent("Francja");
    expect(trigger).toHaveAttribute("aria-expanded", "false");
    expect(trigger).toHaveFocus();
  });

  it("single: Enter picks the first match", async () => {
    const u = userEvent.setup();
    render(<Single />);

    await u.click(screen.getByLabelText("Kraj"));
    await u.keyboard("hisz{Enter}");

    expect(screen.getByLabelText("Kraj")).toHaveTextContent("Hiszpania");
  });

  it("multiple: ticks several options and summarises them", async () => {
    const u = userEvent.setup();
    render(<Multiple />);

    await u.click(screen.getByLabelText("Kraje"));
    await u.click(screen.getByRole("checkbox", { name: "Polska" }));
    await u.click(screen.getByRole("checkbox", { name: "Niemcy" }));
    expect(screen.getByLabelText("Kraje")).toHaveTextContent("Polska, Niemcy");

    await u.click(screen.getByRole("checkbox", { name: "Francja" }));
    await u.click(screen.getByRole("checkbox", { name: "Hiszpania" }));
    expect(screen.getByLabelText("Kraje")).toHaveTextContent("Wybrano: 4");

    await u.click(screen.getByRole("checkbox", { name: "Polska" }));
    expect(screen.getByRole("checkbox", { name: "Polska" })).not.toBeChecked();
  });

  it("multiple: blocks a pick over the limit and says so at once", async () => {
    function Limited() {
      const [value, setValue] = useState<string[]>(["PL", "DE"]);
      return (
        <>
          <label htmlFor="pick">Kraje</label>
          <SearchSelect
            id="pick"
            multiple
            {...common}
            value={value}
            onChange={setValue}
            countLabel={(count) => `Wybrano: ${count}`}
            max={2}
            maxMessage="Możesz wybrać maksymalnie 2"
          />
        </>
      );
    }
    const u = userEvent.setup();
    render(<Limited />);
    await u.click(screen.getByLabelText("Kraje"));

    await u.click(screen.getByRole("checkbox", { name: "Francja" }));
    expect(screen.getByRole("checkbox", { name: "Francja" })).not.toBeChecked();
    expect(screen.getByRole("alert")).toHaveTextContent("Możesz wybrać maksymalnie 2");

    // Unticking one makes room: the message goes and the next pick works.
    await u.click(screen.getByRole("checkbox", { name: "Polska" }));
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
    await u.click(screen.getByRole("checkbox", { name: "Francja" }));
    expect(screen.getByRole("checkbox", { name: "Francja" })).toBeChecked();
  });

  it("closes on Escape", async () => {
    const u = userEvent.setup();
    render(<Multiple />);

    await u.click(screen.getByLabelText("Kraje"));
    await u.keyboard("{Escape}");

    expect(screen.queryByLabelText("Szukaj")).not.toBeInTheDocument();
    expect(screen.getByLabelText("Kraje")).toHaveFocus();
  });

  it("without search: focuses the picked option and moves with the arrow keys", async () => {
    function NoSearch() {
      const [value, setValue] = useState("DE");
      return (
        <>
          <label htmlFor="pick">Kraj</label>
          <SearchSelect id="pick" searchable={false} {...common} value={value} onChange={setValue} />
        </>
      );
    }
    render(<NoSearch />);
    await userEvent.click(screen.getByLabelText("Kraj"));
    expect(screen.queryByLabelText("Szukaj")).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Niemcy" })).toHaveFocus();
    await userEvent.keyboard("{ArrowDown}");
    expect(screen.getByRole("button", { name: "Francja" })).toHaveFocus();
    await userEvent.keyboard("{Enter}");
    expect(screen.getByLabelText("Kraj")).toHaveTextContent("Francja");
    expect(screen.getByLabelText("Kraj")).toHaveFocus();
  });
});
