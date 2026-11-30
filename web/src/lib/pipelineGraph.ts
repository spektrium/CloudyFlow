import type { PipelineStatus, PipelineWorkflow } from '~/lib/api/types';

/** Card geometry shared by the layout math and the graph view. */
export const CARD_W = 220;
export const CARD_H = 72;
export const GAP_X = 72;
export const GAP_Y = 16;
export const PAD = 24;
/** Room for the stage title above the first card in a column. */
export const STAGE_HEAD = 28;
/** Padding of the stage frame around its cards. */
export const FRAME = 8;

export interface GraphNode {
  id: string;
  name: string;
  status: PipelineStatus;
  workflowName: string;
  /** Null when the workflow has no steps yet and the node represents the workflow itself. */
  stepPid: number | null;
  column: number;
  row: number;
  x: number;
  y: number;
}

export interface GraphEdge {
  from: string;
  to: string;
  path: string;
}

export interface PipelineGraphLayout {
  nodes: GraphNode[];
  edges: GraphEdge[];
  width: number;
  height: number;
}

export interface StageGroup {
  column: number;
  /** Set when every job in the column belongs to one workflow and the pipeline has several workflows. */
  workflowName: string | null;
  nodes: GraphNode[];
}

export interface StageFrame {
  x: number;
  y: number;
  width: number;
  height: number;
}

export interface TimelineItem {
  id: string;
  name: string;
  status: PipelineStatus;
  stepPid: number | null;
  /** Seconds from the axis start. Absent when this step has no recorded interval. */
  offset?: number;
  /** Seconds. Zero is a recorded instant, not a guessed duration. Absent when there is no interval. */
  duration?: number;
}

export interface TimelineLayout {
  items: TimelineItem[];
  /** Unix seconds. Zero when no step has an interval. */
  start: number;
  end: number;
}

/** Group an already laid-out graph into the columns shown as stage cards. */
export function stageGroups(layout: PipelineGraphLayout): StageGroup[] {
  const grouped = new Map<number, GraphNode[]>();
  for (const node of layout.nodes) {
    const column = grouped.get(node.column) ?? [];
    column.push(node);
    grouped.set(node.column, column);
  }

  const multipleWorkflows = new Set(layout.nodes.map((node) => node.workflowName)).size > 1;

  return [...grouped.entries()]
    .sort((left, right) => left[0] - right[0])
    .map(([column, nodes]) => {
      const ordered = [...nodes].sort((left, right) => left.row - right.row);
      const names = new Set(ordered.map((node) => node.workflowName));
      return {
        column,
        workflowName: multipleWorkflows && names.size === 1 ? [...names][0] : null,
        nodes: ordered,
      };
    });
}

/** Rectangle behind one column, including its title. */
export function stageFrame(stage: StageGroup): StageFrame {
  const left = Math.min(...stage.nodes.map((node) => node.x));
  const top = Math.min(...stage.nodes.map((node) => node.y)) - STAGE_HEAD;
  const bottom = Math.max(...stage.nodes.map((node) => node.y + CARD_H));
  return {
    x: left - FRAME,
    y: top - FRAME,
    width: CARD_W + FRAME * 2,
    height: bottom - top + STAGE_HEAD + FRAME * 2,
  };
}

/** An edge is part of the selection when it touches the selected card. */
export function edgeTouches(edge: GraphEdge, nodeId: string | undefined): boolean {
  if (nodeId === undefined || nodeId === '') {
    return false;
  }
  return edge.from === nodeId || edge.to === nodeId;
}

const OPEN_STATUSES = new Set<PipelineStatus>(['running', 'started']);

/**
 * Place steps on a time axis.
 *
 * A bar exists only when `started` is set and `finished` is set and not earlier,
 * or when the step is still running and `now` closes the open interval.
 * Missing times stay missing.
 */
export function layoutTimeline(pipeline: { workflows?: PipelineWorkflow[] }, now: number): TimelineLayout {
  const rows: Array<TimelineItem & { started?: number; finished?: number }> = [];
  for (const workflow of pipeline.workflows ?? []) {
    const steps = workflow.children ?? [];
    if (steps.length === 0) {
      rows.push({
        id: `${workflow.pid}:workflow`,
        name: workflow.name,
        status: workflow.state,
        stepPid: null,
        started: workflow.started,
        finished: workflow.finished,
      });
      continue;
    }
    for (const step of steps) {
      rows.push({
        id: `${workflow.pid}:${step.pid}`,
        name: step.name,
        status: step.state,
        stepPid: step.pid,
        started: step.started,
        finished: step.finished,
      });
    }
  }

  const intervals = rows.map((row) => intervalOf(row, now));
  let start = Number.POSITIVE_INFINITY;
  let end = 0;
  for (const interval of intervals) {
    if (!interval) {
      continue;
    }
    start = Math.min(start, interval.started);
    end = Math.max(end, interval.finished);
  }
  if (!Number.isFinite(start)) {
    start = 0;
    end = 0;
  }

  return {
    start,
    end,
    items: rows.map((row, index) => {
      const interval = intervals[index];
      const item: TimelineItem = {
        id: row.id,
        name: row.name,
        status: row.status,
        stepPid: row.stepPid,
      };
      if (interval) {
        item.offset = interval.started - start;
        item.duration = interval.finished - interval.started;
      }
      return item;
    }),
  };
}

function intervalOf(
  row: { status: PipelineStatus; started?: number; finished?: number },
  now: number,
): { started: number; finished: number } | null {
  if (row.started === undefined || row.started <= 0) {
    return null;
  }
  let finished: number | undefined;
  if (row.finished !== undefined && row.finished > 0) {
    finished = row.finished;
  }
  if (finished === undefined && OPEN_STATUSES.has(row.status)) {
    finished = Math.max(now, row.started);
  }
  if (finished === undefined || finished < row.started) {
    return null;
  }
  return { started: row.started, finished };
}

interface Item {
  id: string;
  name: string;
  status: PipelineStatus;
  workflowName: string;
  stepPid: number | null;
  deps: string[];
  order: number;
}

/**
 * Lay out a pipeline the way the agent will run it.
 *
 * Steps with no `depends_on` anywhere in the workflow are sequential: each step
 * waits for the previous one. If any step declares `depends_on`, those edges are
 * used and steps with an empty list start immediately. A workflow `depends_on`
 * connects the exits of the dependency to the entries of the dependent workflow.
 * A cycle falls back to a straight sequence so the view still renders.
 */
export function layoutPipeline(pipeline: { workflows?: PipelineWorkflow[] }): PipelineGraphLayout {
  const items = buildItems(pipeline.workflows ?? []);
  if (items.length === 0) {
    return { nodes: [], edges: [], width: 0, height: 0 };
  }

  const ids = items.map((item) => item.id);
  const depMap = new Map(items.map((item) => [item.id, item.deps]));
  const layers = layerByDeps(ids, depMap) ?? sequentialLayers(ids);
  const nodes = placeNodes(items, layers);
  const edges = items.flatMap((item) =>
    item.deps
      .filter((dep) => layers.has(dep))
      .map((dep) => {
        const from = nodes.find((node) => node.id === dep);
        const to = nodes.find((node) => node.id === item.id);
        return {
          from: dep,
          to: item.id,
          path: from && to ? edgePath(from, to) : '',
        };
      })
      .filter((edge) => edge.path !== ''),
  );

  const right = Math.max(...nodes.map((node) => node.x + CARD_W));
  const bottom = Math.max(...nodes.map((node) => node.y + CARD_H));

  return {
    nodes,
    edges,
    width: right + PAD,
    height: bottom + PAD,
  };
}

export function edgePath(from: GraphNode, to: GraphNode): string {
  const x1 = from.x + CARD_W;
  const y1 = from.y + CARD_H / 2;
  const x2 = to.x;
  const y2 = to.y + CARD_H / 2;
  const bend = Math.max(24, (x2 - x1) / 2);
  return `M ${x1} ${y1} C ${x1 + bend} ${y1}, ${x2 - bend} ${y2}, ${x2} ${y2}`;
}

function buildItems(workflows: PipelineWorkflow[]): Item[] {
  const items: Item[] = [];
  const workflowByName = new Map<string, PipelineWorkflow>();
  for (const workflow of workflows) {
    if (!workflowByName.has(workflow.name)) {
      workflowByName.set(workflow.name, workflow);
    }
  }

  let order = 0;
  for (const workflow of workflows) {
    const steps = workflow.children ?? [];
    if (steps.length === 0) {
      items.push({
        id: `${workflow.pid}:workflow`,
        name: workflow.name,
        status: workflow.state,
        workflowName: workflow.name,
        stepPid: null,
        deps: [],
        order: order++,
      });
      continue;
    }

    const explicit = steps.some((step) => (step.depends_on?.length ?? 0) > 0);
    const byName = new Map<string, (typeof steps)[number]>();
    for (const step of steps) {
      if (!byName.has(step.name)) {
        byName.set(step.name, step);
      }
    }

    steps.forEach((step, index) => {
      const deps: string[] = [];
      if (explicit) {
        for (const name of step.depends_on ?? []) {
          const target = byName.get(name);
          if (target && target.pid !== step.pid) {
            deps.push(`${workflow.pid}:${target.pid}`);
          }
        }
      } else if (index > 0) {
        deps.push(`${workflow.pid}:${steps[index - 1].pid}`);
      }
      items.push({
        id: `${workflow.pid}:${step.pid}`,
        name: step.name,
        status: step.state,
        workflowName: workflow.name,
        stepPid: step.pid,
        deps,
        order: order++,
      });
    });
  }

  for (const workflow of workflows) {
    const entries = items.filter((item) => item.id.startsWith(`${workflow.pid}:`) && item.deps.length === 0);
    for (const depName of workflow.depends_on ?? []) {
      const dependency = workflowByName.get(depName);
      if (!dependency || dependency.pid === workflow.pid) {
        continue;
      }
      for (const exit of exitsOf(items, dependency.pid)) {
        for (const entry of entries) {
          if (!entry.deps.includes(exit.id)) {
            entry.deps.push(exit.id);
          }
        }
      }
    }
  }

  return items;
}

function exitsOf(items: Item[], workflowPid: number): Item[] {
  const owned = items.filter((item) => item.id.startsWith(`${workflowPid}:`));
  const hasSuccessor = new Set<string>();
  for (const item of owned) {
    for (const dep of item.deps) {
      if (dep.startsWith(`${workflowPid}:`)) {
        hasSuccessor.add(dep);
      }
    }
  }
  return owned.filter((item) => !hasSuccessor.has(item.id));
}

function layerByDeps(ids: string[], deps: Map<string, string[]>): Map<string, number> | null {
  const known = new Set(ids);
  const indegree = new Map<string, number>(ids.map((id) => [id, 0]));
  const outgoing = new Map<string, string[]>(ids.map((id) => [id, []]));

  for (const id of ids) {
    for (const dep of deps.get(id) ?? []) {
      if (!known.has(dep) || dep === id) {
        continue;
      }
      indegree.set(id, (indegree.get(id) ?? 0) + 1);
      outgoing.get(dep)?.push(id);
    }
  }

  const layers = new Map<string, number>();
  let frontier = ids.filter((id) => indegree.get(id) === 0);
  let layer = 0;
  let seen = 0;

  while (frontier.length > 0) {
    const next: string[] = [];
    for (const id of frontier) {
      layers.set(id, layer);
      seen += 1;
      for (const child of outgoing.get(id) ?? []) {
        const remaining = (indegree.get(child) ?? 1) - 1;
        indegree.set(child, remaining);
        if (remaining === 0) {
          next.push(child);
        }
      }
    }
    frontier = next;
    layer += 1;
  }

  return seen === ids.length ? layers : null;
}

function sequentialLayers(ids: string[]): Map<string, number> {
  return new Map(ids.map((id, index) => [id, index]));
}

function placeNodes(items: Item[], layers: Map<string, number>): GraphNode[] {
  const grouped = new Map<number, Item[]>();
  for (const item of items) {
    const column = layers.get(item.id) ?? 0;
    const columnItems = grouped.get(column) ?? [];
    columnItems.push(item);
    grouped.set(column, columnItems);
  }

  const nodes: GraphNode[] = [];
  for (const [column, columnItems] of grouped) {
    columnItems.sort((a, b) => a.order - b.order);
    columnItems.forEach((item, row) => {
      nodes.push({
        id: item.id,
        name: item.name,
        status: item.status,
        workflowName: item.workflowName,
        stepPid: item.stepPid,
        column,
        row,
        x: PAD + column * (CARD_W + GAP_X),
        y: PAD + STAGE_HEAD + row * (CARD_H + GAP_Y),
      });
    });
  }

  return nodes;
}
