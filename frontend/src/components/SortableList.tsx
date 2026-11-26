"use client";

import React from "react";
import {
  DndContext,
  DragEndEvent,
  KeyboardSensor,
  PointerSensor,
  closestCenter,
  useSensor,
  useSensors,
} from "@dnd-kit/core";
import {
  SortableContext,
  arrayMove,
  rectSortingStrategy,
  sortableKeyboardCoordinates,
  useSortable,
  verticalListSortingStrategy,
} from "@dnd-kit/sortable";
import { CSS } from "@dnd-kit/utilities";
import { GripVertical } from "lucide-react";

type SortableRenderProps = {
  dragHandleProps: Record<string, any>;
  isDragging: boolean;
};

function SortableItemWrapper({
  id,
  className,
  children,
}: {
  id: string;
  className?: string;
  children: (props: SortableRenderProps) => React.ReactNode;
}) {
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({ id });
  const style: React.CSSProperties = {
    transform: CSS.Transform.toString(transform),
    transition,
    zIndex: isDragging ? 40 : undefined,
    position: isDragging ? "relative" : undefined,
  };
  return (
    <div
      ref={setNodeRef}
      style={style}
      className={`${className || ""} ${isDragging ? "ring-2 ring-teal-500 shadow-lg opacity-90" : ""}`}
    >
      {children({
        dragHandleProps: { ...attributes, ...listeners },
        isDragging,
      })}
    </div>
  );
}

export function DragHandle({
  dragHandleProps,
  title = "Drag to reorder",
}: {
  dragHandleProps: Record<string, any>;
  title?: string;
}) {
  return (
    <button
      type="button"
      {...dragHandleProps}
      title={title}
      className="cursor-grab active:cursor-grabbing p-0.5 rounded text-[var(--fg-muted)] hover:text-[var(--fg)] hover:bg-[var(--surface)] touch-none select-none shrink-0"
      aria-label={title}
    >
      <GripVertical className="w-4 h-4" />
    </button>
  );
}

export function SortableList<T>({
  items,
  getId,
  onReorder,
  strategy = "vertical",
  containerClassName,
  itemClassName,
  renderItem,
}: {
  items: T[];
  getId: (item: T) => string;
  onReorder: (nextItems: T[]) => void;
  strategy?: "vertical" | "grid";
  containerClassName?: string;
  itemClassName?: string;
  renderItem: (item: T, index: number, props: SortableRenderProps) => React.ReactNode;
}) {
  const sensors = useSensors(
    useSensor(PointerSensor, {
      activationConstraint: { distance: 4 },
    }),
    useSensor(KeyboardSensor, {
      coordinateGetter: sortableKeyboardCoordinates,
    }),
  );

  const ids = items.map(getId);

  const handleDragEnd = (event: DragEndEvent) => {
    const { active, over } = event;
    if (!over || active.id === over.id) return;
    const oldIndex = ids.indexOf(String(active.id));
    const newIndex = ids.indexOf(String(over.id));
    if (oldIndex === -1 || newIndex === -1 || oldIndex === newIndex) return;
    onReorder(arrayMove(items, oldIndex, newIndex));
  };

  return (
    <DndContext sensors={sensors} collisionDetection={closestCenter} onDragEnd={handleDragEnd}>
      <SortableContext
        items={ids}
        strategy={strategy === "grid" ? rectSortingStrategy : verticalListSortingStrategy}
      >
        <div className={containerClassName}>
          {items.map((item, index) => {
            const id = getId(item);
            return (
              <SortableItemWrapper key={id} id={id} className={itemClassName}>
                {(props) => renderItem(item, index, props)}
              </SortableItemWrapper>
            );
          })}
        </div>
      </SortableContext>
    </DndContext>
  );
}
