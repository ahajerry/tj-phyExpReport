import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { chapter9Experiments } from '../src/chapter9-experiments.ts'
import { parseExperimentImport, buildImportPrompt } from '../src/lib/experiment-data.ts'
import { readSavedExperimentValues, experimentStorageKey } from '../src/lib/structured-experiment-storage.ts'

const saved = new Map()
globalThis.localStorage = { getItem: key => saved.get(key) ?? null }
const cases = JSON.parse(readFileSync(new URL('../server/testdata/chapter9-reference.json', import.meta.url), 'utf8'))
const backend = JSON.parse(readFileSync(new URL('../server/internal/experiments/chapter9-specs.json', import.meta.url), 'utf8'))
assert.deepEqual(backend, chapter9Experiments)
assert.equal(new Set(chapter9Experiments.map(x => x.id)).size, chapter9Experiments.length)
for (const experiment of chapter9Experiments) {
  const sample = cases.find(x => x.payload.experimentId === experiment.id)?.payload
  assert.ok(sample, `missing ${experiment.id} sample`)
  const flat = { ...sample.data, ...sample.parameters }
  const parsed = parseExperimentImport(JSON.stringify(flat), experiment)
  assert.deepEqual(parsed, { data: sample.data, parameters: sample.parameters })
  saved.set(experimentStorageKey(experiment.id), JSON.stringify({ ...sample, reportInfo: {} }))
  assert.deepEqual(readSavedExperimentValues(experiment).data, sample.data)
  const prompt = buildImportPrompt(experiment)
  for (const item of experiment.measurements) {
    assert.ok(prompt.includes(`${item.minCount} 至 ${item.maxCount}`))
    assert.ok(prompt.includes(item.id))
  }
  const first = experiment.measurements[0]
  for (const optional of experiment.measurements.filter(x => x.minCount === 0)) {
    const group = experiment.measurements.filter(x => x.group === optional.group)
    const optionalReadings = structuredClone(sample)
    for (const item of group) optionalReadings.data[item.id] = ['1.000']
    saved.set(experimentStorageKey(experiment.id), JSON.stringify(optionalReadings))
    assert.deepEqual(readSavedExperimentValues(experiment).data, optionalReadings.data)
    assert.deepEqual(parseExperimentImport(JSON.stringify({ ...optionalReadings.data, ...sample.parameters }), experiment).data, optionalReadings.data)
    for (const item of group) optionalReadings.data[item.id] = []
    saved.set(experimentStorageKey(experiment.id), JSON.stringify(optionalReadings))
    assert.deepEqual(readSavedExperimentValues(experiment).data, optionalReadings.data)
    const missing = { ...optionalReadings.data, ...sample.parameters }
    delete missing[optional.id]
    assert.throws(() => parseExperimentImport(JSON.stringify(missing), experiment))
  }
  const fewer = structuredClone(flat)
  fewer[first.id] = []
  assert.throws(() => parseExperimentImport(JSON.stringify(fewer), experiment), /读数/)
  const unequal = structuredClone(flat)
  const grouped = experiment.measurements.find(item => experiment.measurements.filter(other => other.group === item.group).length > 1)
  assert.ok(grouped, `${experiment.id} has no paired reading group`)
  unequal[grouped.id] = [...unequal[grouped.id], '1.00']
  assert.throws(() => parseExperimentImport(JSON.stringify(unequal), experiment), /数量必须一致|读数/)
  const corrupt = structuredClone(sample)
  if (corrupt.data[first.id].length === first.maxCount) corrupt.data[first.id][first.maxCount - 1] = '0.0100'
  else corrupt.data[first.id] = [...corrupt.data[first.id], '0.0100']
  saved.set(experimentStorageKey(experiment.id), JSON.stringify(corrupt))
  const restored = readSavedExperimentValues(experiment)
  for (const item of experiment.measurements.filter(x => x.group === first.group)) assert.equal(restored.data[item.id].length, restored.data[first.id].length)
  assert.equal(restored.data[first.id].at(-1), '0.0100')
}
console.log(`第九章 ${chapter9Experiments.length} 个入口：字段目录、JSON 导入、组行数与缓存文本保留通过`)
