import { useState, useRef, useCallback } from "react";
import { Icon } from "./Icon";
import type { Theme } from "../theme";

export interface ScrubbableNumberInputProps {
  label: string;
  value: number;
  placeholder?: string;
  min?: number;
  max?: number;
  step?: number;
  precision?: number;
  theme: Theme;
  onChange: (val: number) => void;
}

export function ScrubbableNumberInput({
  label,
  value,
  placeholder,
  min = 0,
  max,
  step = 1,
  precision = 0,
  theme,
  onChange,
}: ScrubbableNumberInputProps) {
  const [isDragging, setIsDragging] = useState(false);
  const dragStartX = useRef<number>(0);
  const dragStartVal = useRef<number>(0);

  const clampVal = useCallback(
    (v: number): number => {
      let res = v;
      if (min !== undefined && res < min) res = min;
      if (max !== undefined && res > max) res = max;
      return Number(res.toFixed(precision));
    },
    [min, max, precision],
  );

  const handlePointerDown = (e: React.PointerEvent) => {
    // Only drag with primary mouse button
    if (e.button !== 0) return;
    e.preventDefault();
    e.currentTarget.setPointerCapture(e.pointerId);

    setIsDragging(true);
    dragStartX.current = e.clientX;
    dragStartVal.current = value || 0;
  };

  const handlePointerMove = (e: React.PointerEvent) => {
    if (!isDragging) return;

    const deltaX = e.clientX - dragStartX.current;
    // Step multiplier: shift = 10x, alt = 0.1x
    let multiplier = 1;
    if (e.shiftKey) multiplier = 10;
    if (e.altKey) multiplier = 0.1;

    // 1 step per 6px of horizontal drag
    const stepsDelta = Math.round(deltaX / 6) * step * multiplier;
    const nextVal = clampVal(dragStartVal.current + stepsDelta);
    onChange(nextVal);
  };

  const handlePointerUp = (e: React.PointerEvent) => {
    if (isDragging) {
      try {
        e.currentTarget.releasePointerCapture(e.pointerId);
      } catch {
        // ignore if already released
      }
      setIsDragging(false);
    }
  };

  const handleStep = (direction: 1 | -1) => {
    const nextVal = clampVal((value || 0) + direction * step);
    onChange(nextVal);
  };

  const displayVal = value > 0 ? (precision > 0 ? value.toFixed(precision) : String(value)) : "";

  return (
    <div className="flex flex-col gap-1.5 select-none">
      {/* Figma-style scrub label */}
      <div
        onPointerDown={handlePointerDown}
        onPointerMove={handlePointerMove}
        onPointerUp={handlePointerUp}
        onPointerCancel={handlePointerUp}
        title="Drag left/right to scrub value, Shift for 10x"
        className={`flex items-center justify-between text-[11px] font-medium tracking-wide transition-colors cursor-ew-resize group ${
          isDragging ? "text-primary font-semibold" : "opacity-75 hover:opacity-100"
        }`}
      >
        <span className="flex items-center gap-1">
          <span className="truncate">{label}</span>
        </span>
        <span
          className={`text-[9px] px-1 py-0.2 rounded transition-opacity ${
            isDragging
              ? "opacity-100 bg-primary/20 text-primary"
              : "opacity-0 group-hover:opacity-60"
          }`}
        >
          {isDragging ? "Scrubbing..." : "drag ↔"}
        </span>
      </div>

      {/* Input container with sleek step controls and NO native spinners */}
      <div
        className={`relative flex items-center h-8.5 rounded-xl transition-all shadow-xs ${
          isDragging ? "ring-2 ring-primary/50" : "focus-within:ring-2 focus-within:ring-primary/40"
        }`}
        style={{ background: theme.secondary }}
      >
        <input
          type="number"
          step={step}
          min={min}
          max={max}
          value={displayVal}
          placeholder={placeholder}
          onChange={(e) => {
            const raw = e.target.value;
            if (raw === "") {
              onChange(0);
            } else {
              const num = parseFloat(raw);
              if (!isNaN(num)) {
                onChange(clampVal(num));
              }
            }
          }}
          className="w-full h-full pl-3 pr-14 text-xs bg-transparent outline-none font-medium tabular-nums [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
          style={{ color: theme.foreground }}
        />

        {/* Micro step buttons */}
        <div className="absolute right-1 flex items-center gap-0.5">
          <button
            type="button"
            onClick={() => handleStep(-1)}
            disabled={min !== undefined && value <= min}
            title={`Decrease (-${step})`}
            className="size-6 rounded-lg flex items-center justify-center opacity-60 hover:opacity-100 hover:bg-black/10 dark:hover:bg-white/10 transition-colors disabled:opacity-20 cursor-pointer"
          >
            <Icon name="minus" size={12} />
          </button>
          <button
            type="button"
            onClick={() => handleStep(1)}
            disabled={max !== undefined && value >= max}
            title={`Increase (+${step})`}
            className="size-6 rounded-lg flex items-center justify-center opacity-60 hover:opacity-100 hover:bg-black/10 dark:hover:bg-white/10 transition-colors disabled:opacity-20 cursor-pointer"
          >
            <Icon name="plus" size={12} />
          </button>
        </div>
      </div>
    </div>
  );
}
