# src/research_crew/crew.py
from crewai import Agent, Crew, Process, Task
from crewai.project import CrewBase, agent, crew, task
from crewai_tools import SerperDevTool
from crewai.agents.agent_builder.base_agent import BaseAgent
from typing import List

@CrewBase
class ResearchCrew():
	"""Research crew for comprehensive topic analysis and reporting"""

	# These are type hints only.
	# Crewai creates and fills these lists automatically at runtime.
	agents: List[BaseAgent]
	tasks: List[Task]

	@agent  # Registers this method as an agent factory
	def researcher(self) -> Agent:
		return Agent(
			config=self.agents_config['researcher'],  # pulled from agents.yaml
			verbose=True,
			tools=[SerperDevTool()]
		)

	@agent  # Another agent added to the internal agents list
	def analyst(self) -> Agent:
		return Agent(
			config=self.agents_config['analyst'],
			verbose=True
		)

	@task  # Registers a task that crewai links to agents
	def research_task(self) -> Task:
		return Task(
			config=self.tasks_config['research_task']
		)

	@task
	def analysis_task(self) -> Task:
		return Task(
			config=self.tasks_config['analysis_task'],
			output_file='output/report.md'
		)

	@crew  # final assembly: builds crew from collected agents + tasks
	def crew(self) -> Crew:
		"""Creates the research crew"""
		return Crew(
			agents=self.agents,
			tasks=self.tasks,
			process=Process.sequential,
			verbose=True,
		)
