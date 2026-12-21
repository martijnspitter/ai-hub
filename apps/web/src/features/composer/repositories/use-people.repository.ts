import { useSelector } from "react-redux";
import { selectPeople } from "../store/people.slice";
import type { Person } from "../types/composer.types";

export function usePeopleRepository(): readonly Person[] {
	return useSelector(selectPeople);
}
