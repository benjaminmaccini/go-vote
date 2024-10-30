import { useSortable } from "@dnd-kit/sortable";
import { CSS } from "@dnd-kit/utilities";
import styles from "./index.module.css";

interface Props {
  id: string;
  name: string;
}

export const Candidate = ({ id, name }: Props) => {
  const { attributes, listeners, setNodeRef, transform, transition } =
    useSortable({ id });

  return (
    <li
      ref={setNodeRef}
      {...attributes}
      {...listeners}
      className={styles.candidate}
      style={{
        transform: CSS.Transform.toString(transform),
        transition,
      }}
    >
      {name}
    </li>
  );
};
