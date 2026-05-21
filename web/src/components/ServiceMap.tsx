import { useEffect, useRef } from 'react'
import * as d3 from 'd3'
import { DependencyInfo } from '../api/client'

interface ServiceMapProps {
  dependencies: DependencyInfo[]
}

export default function ServiceMap({ dependencies }: ServiceMapProps) {
  const svgRef = useRef<SVGSVGElement>(null)

  useEffect(() => {
    if (!svgRef.current || dependencies.length === 0) return

    const svg = d3.select(svgRef.current)
    svg.selectAll('*').remove()

    const width = 600
    const height = 400

    const nodes = Array.from(
      new Set(dependencies.flatMap(d => [d.source, d.target]))
    ).map(name => ({ id: name }))

    const links = dependencies.map(d => ({
      source: d.source,
      target: d.target,
      type: d.type,
    }))

    const simulation = d3.forceSimulation(nodes)
      .force('link', d3.forceLink(links).id((d: any) => d.id).distance(120))
      .force('charge', d3.forceManyBody().strength(-300))
      .force('center', d3.forceCenter(width / 2, height / 2))
      .force('collision', d3.forceCollide().radius(50))

    const link = svg.append('g')
      .selectAll('line')
      .data(links)
      .join('line')
      .attr('stroke', '#475569')
      .attr('stroke-width', 2)

    const node = svg.append('g')
      .selectAll('g')
      .data(nodes)
      .join('g')
      .call(d3.drag<SVGGElement, any>()
        .on('start', dragStarted)
        .on('drag', dragged)
        .on('end', dragEnded)
      )

    node.append('circle')
      .attr('r', 30)
      .attr('fill', '#3b82f6')
      .attr('stroke', '#60a5fa')
      .attr('stroke-width', 2)

    node.append('text')
      .text((d: any) => d.id)
      .attr('text-anchor', 'middle')
      .attr('dy', '0.35em')
      .attr('fill', '#f1f5f9')
      .attr('font-size', '10px')

    simulation.on('tick', () => {
      link
        .attr('x1', (d: any) => d.source.x)
        .attr('y1', (d: any) => d.source.y)
        .attr('x2', (d: any) => d.target.x)
        .attr('y2', (d: any) => d.target.y)

      node.attr('transform', (d: any) => `translate(${d.x},${d.y})`)
    })

    function dragStarted(event: any, d: any) {
      if (!event.active) simulation.alphaTarget(0.3).restart()
      d.fx = d.x
      d.fy = d.y
    }

    function dragged(event: any, d: any) {
      d.fx = event.x
      d.fy = event.y
    }

    function dragEnded(event: any, d: any) {
      if (!event.active) simulation.alphaTarget(0)
      d.fx = null
      d.fy = null
    }

    return () => {
      simulation.stop()
    }
  }, [dependencies])

  return (
    <svg
      ref={svgRef}
      width="100%"
      height="400"
      style={{ background: '#1e293b', borderRadius: '8px' }}
    />
  )
}
