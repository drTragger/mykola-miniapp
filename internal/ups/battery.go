package ups

func GetBatterySnapshot() (BatteryResponse, error) {
	resp, err := GetSnapshot()
	if err != nil {
		return BatteryResponse{}, err
	}

	out := BatteryResponse{
		OK:            resp.OK,
		CollectedAt:   resp.CollectedAt,
		Error:         resp.Error,
		Stale:         resp.Stale,
		LastSuccessAt: resp.LastSuccessAt,
		StatusCode:    resp.Status.Code,
		StatusLevel:   resp.Status.Level,
	}

	// When the UPS cannot be read the old percentage would be misleading: omit it.
	if resp.Status.Level == LevelOffline || !resp.HasData {
		out.Offline = true
		return out, nil
	}

	out.BatteryPercent = resp.Data.BatteryPercent
	return out, nil
}

func GetBatterySnapshotFresh() (BatteryResponse, error) {
	resp, err := Collect()
	if err != nil {
		return BatteryResponse{}, err
	}

	return BatteryResponse{
		OK:             true,
		CollectedAt:    resp.CollectedAt,
		BatteryPercent: resp.Data.BatteryPercent,
	}, nil
}
