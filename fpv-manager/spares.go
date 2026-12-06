package main

import (
	"context"
	"fmt"
	"strconv"
)

// partSpares returns, per drones.<col> (e.g. "fc_id"), part id → how many are
// free if the given drone is ignored: owned minus installed on other drones
// (motors count motor_count each). Used to warn when picking a part with no spare.
func (a *App) partSpares(ctx context.Context, excludeDrone int) map[string]map[string]int {
	out := map[string]map[string]int{}
	for _, pt := range partTypes {
		used := "COUNT(d.id)"
		if pt.Motor {
			used = "COALESCE(SUM(d.motor_count),0)"
		}
		rows, err := a.db.Query(ctx, fmt.Sprintf(`
            SELECT x.id, COALESCE(ic.count,0) - %s
            FROM %s x
            LEFT JOIN item_counts ic ON ic.item_type='%s' AND ic.item_id=x.id
            LEFT JOIN drones d ON d.%s=x.id AND d.id<>$1 AND d.status<>'retired'
            GROUP BY x.id, ic.count`, used, pt.Table, pt.Key, pt.DroneCol), excludeDrone)
		if err != nil {
			continue
		}
		m := map[string]int{}
		for rows.Next() {
			var id, spare int
			if rows.Scan(&id, &spare) == nil {
				m[strconv.Itoa(id)] = spare
			}
		}
		rows.Close()
		out[pt.DroneCol] = m
	}
	return out
}
