import { describe, expect, it } from 'vitest';

import type { PipelineStatus, PipelineStep, PipelineWorkflow } from '~/lib/api/types';

import { edgeTouches, layoutPipeline, layoutTimeline, stageFrame, stageGroups } from './pipelineGraph';

function step(pid: number, name: string, dependsOn?: string[], state: PipelineStatus = 'success'): PipelineStep {
  return {
    id: pid,
    uuid: `uuid-${pid}`,
    pipeline_id: 1,
    pid,
    ppid: 1,
    name,
    state,
    exit_code: 0,
    depends_on: dependsOn,
  };
}

function workflow(
  pid: number,
  name: string,
  children: PipelineStep[],
  dependsOn?: string[],
  state: PipelineStatus = 'success',
): PipelineWorkflow {
  return {
    id: pid,
    pipeline_id: 1,
    pid,
    name,
    state,
    depends_on: dependsOn,
    children,
  };
}

describe('layoutPipeline', () => {
  it('places a workflow without depends_on in execution order', () => {
    const layout = layoutPipeline({
      workflows: [workflow(1, 'ci', [step(1, 'lint'), step(2, 'test'), step(3, 'build')])],
    });

    expect(layout.nodes.map((node) => [node.name, node.column, node.row])).toEqual([
      ['lint', 0, 0],
      ['test', 1, 0],
      ['build', 2, 0],
    ]);
    expect(layout.edges.map((edge) => [edge.from, edge.to])).toEqual([
      ['1:1', '1:2'],
      ['1:2', '1:3'],
    ]);
  });

  it('keeps independent steps in one column and joins them at the dependent step', () => {
    const layout = layoutPipeline({
      workflows: [
        workflow(1, 'ci', [
          step(1, 'tofu validate', []),
          step(2, 'ansible lint', []),
          step(3, 'tofu plan', ['tofu validate', 'ansible lint']),
        ]),
      ],
    });

    const byName = Object.fromEntries(layout.nodes.map((node) => [node.name, node]));
    expect(byName['tofu validate'].column).toBe(0);
    expect(byName['ansible lint'].column).toBe(0);
    expect(byName['tofu validate'].row).not.toBe(byName['ansible lint'].row);
    expect(byName['tofu plan'].column).toBe(1);
    expect(layout.edges).toHaveLength(2);
  });

  it('starts a dependent workflow after the workflow it waits for', () => {
    const layout = layoutPipeline({
      workflows: [
        workflow(1, 'plan', [step(1, 'tofu plan')]),
        workflow(2, 'deploy', [step(2, 'tofu apply')], ['plan']),
      ],
    });

    const plan = layout.nodes.find((node) => node.name === 'tofu plan');
    const apply = layout.nodes.find((node) => node.name === 'tofu apply');
    expect(plan).toBeDefined();
    expect(apply).toBeDefined();
    expect(apply!.column).toBeGreaterThan(plan!.column);
    expect(layout.edges.map((edge) => [edge.from, edge.to])).toContainEqual(['1:1', '2:2']);
  });

  it('still renders every step when dependencies form a cycle', () => {
    const layout = layoutPipeline({
      workflows: [workflow(1, 'ci', [step(1, 'a', ['b']), step(2, 'b', ['a'])])],
    });

    expect(layout.nodes.map((node) => node.name).sort()).toEqual(['a', 'b']);
  });

  it('shows a workflow that has not created steps yet', () => {
    const layout = layoutPipeline({
      workflows: [workflow(4, 'deploy', [], undefined, 'pending')],
    });

    expect(layout.nodes).toEqual([
      expect.objectContaining({
        name: 'deploy',
        status: 'pending',
        stepPid: null,
        column: 0,
      }),
    ]);
  });

  it('returns an empty layout when the pipeline has no workflows', () => {
    expect(layoutPipeline({ workflows: [] })).toEqual({ nodes: [], edges: [], width: 0, height: 0 });
  });

  it('draws a curve from the source card to a card two columns away', () => {
    const layout = layoutPipeline({
      workflows: [workflow(1, 'ci', [step(1, 'a', []), step(2, 'b', ['a']), step(3, 'c', ['a'])])],
    });

    const from = layout.nodes.find((node) => node.name === 'a');
    const to = layout.nodes.find((node) => node.name === 'c');
    const edge = layout.edges.find((item) => item.from === '1:1' && item.to === '1:3');
    expect(from).toBeDefined();
    expect(to).toBeDefined();
    expect(to!.column).toBe(from!.column + 1);
    expect(edge?.path).toContain(`M ${from!.x + 220}`);
    expect(edge?.path).toContain(`${to!.x} `);
  });

  it('keeps an edge that skips an intermediate column', () => {
    const layout = layoutPipeline({
      workflows: [workflow(1, 'ci', [step(1, 'a', []), step(2, 'b', ['a']), step(3, 'c', ['a', 'b'])])],
    });

    const source = layout.nodes.find((node) => node.name === 'a');
    const target = layout.nodes.find((node) => node.name === 'c');
    expect(target!.column).toBeGreaterThan((source?.column ?? 0) + 1);
    expect(layout.edges.map((edge) => [edge.from, edge.to])).toContainEqual(['1:1', '1:3']);
    expect(edgeTouches(layout.edges[0], '1:3')).toBe(layout.edges[0].to === '1:3' || layout.edges[0].from === '1:3');
  });

  it('frames a column around its cards and title', () => {
    const layout = layoutPipeline({
      workflows: [workflow(1, 'ci', [step(1, 'lint'), step(2, 'test')])],
    });
    const frame = stageFrame(stageGroups(layout)[0]);
    const card = layout.nodes[0];
    expect(frame.x).toBeLessThan(card.x);
    expect(frame.y).toBeLessThan(card.y);
    expect(frame.x + frame.width).toBeGreaterThan(card.x + 220);
  });

  it('omits a timeline bar when a step has no recorded times', () => {
    const timeline = layoutTimeline(
      { workflows: [workflow(1, 'ci', [step(1, 'lint'), { ...step(2, 'test'), started: 100, finished: 130 }])] },
      200,
    );

    expect(timeline.items.map((item) => item.duration)).toEqual([undefined, 30]);
    expect(timeline.start).toBe(100);
    expect(timeline.end).toBe(130);
  });

  it('closes a running step at the supplied clock and ignores a finished time that precedes the start', () => {
    const timeline = layoutTimeline(
      {
        workflows: [
          workflow(1, 'ci', [
            { ...step(1, 'build', [], 'running'), started: 50 },
            { ...step(2, 'bad'), started: 80, finished: 10 },
          ]),
        ],
      },
      80,
    );

    expect(timeline.items[0]).toMatchObject({ offset: 0, duration: 30 });
    expect(timeline.items[1].duration).toBeUndefined();
  });

  it('labels each column with the workflow that owns it', () => {
    const layout = layoutPipeline({
      workflows: [
        workflow(1, 'plan', [step(1, 'tofu plan')]),
        workflow(2, 'lint', [step(2, 'ansible lint')], ['plan']),
      ],
    });

    expect(stageGroups(layout).map((stage) => stage.workflowName)).toEqual(['plan', 'lint']);
  });
});
