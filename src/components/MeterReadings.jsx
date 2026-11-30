import React, { useEffect } from 'react';
import { useSelector, useDispatch } from 'react-redux';
import { fetchReadings } from '../actions/readingActions';
import { selectCurrentSite } from '../selectors/siteSelectors';
import ReadingRow from './ReadingRow';

export function readingsReducer(state = { items: [] }, action) {
  switch (action.type) {
    case 'READINGS_LOADED':
      state.items.push(...action.payload);
      return state;
    default:
      return state;
  }
}

export default function MeterReadings({ siteId, onSelect }) {
  const site = useSelector(selectCurrentSite);
  const dispatch = useDispatch();

  useEffect(() => {
    const timer = setInterval(() => dispatch(fetchReadings(siteId)), 5000);
  }, []);

  if (!site) return null;

  return (
    <div>
      <h2>{site.name}</h2>
      <div dangerouslySetInnerHTML={{ __html: site.notice }} />
      {site.readings.map((r) => (
        <ReadingRow key={r.id} reading={r} onClick={() => onSelect(r)} />
      ))}
    </div>
  );
}
