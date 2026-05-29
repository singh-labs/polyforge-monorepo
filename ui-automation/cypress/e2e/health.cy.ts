describe('Task Management Dashboard', () => {
  beforeEach(() => {
    cy.visit('/')
  })

  it('should load the dashboard', () => {
    cy.contains('Polyforge').should('be.visible')
    cy.contains('Task Management & Orchestration POC').should('be.visible')
    cy.contains('Total Tasks').should('be.visible')
    cy.contains('Pending').should('be.visible')
  })

  it('should open create task modal', () => {
    cy.contains('New Task').click()
    cy.contains('Create Task').should('be.visible')
    cy.get('input[placeholder="e.g. Deploy monitoring stack"]').should('be.visible')
    cy.contains('Cancel').click()
    cy.contains('Create Task').should('not.exist')
  })

  it('should create a task', () => {
    const taskName = `Test Task ${new Date().getTime()}`
    
    cy.contains('New Task').click()
    cy.get('input[placeholder="e.g. Deploy monitoring stack"]').type(taskName)
    cy.get('textarea').type('Automated UI test task description')
    cy.get('select').select('high')
    cy.get('form').contains('Create Task').click()

    // Modal should close and task should appear in the Pending column
    cy.contains('Create Task').should('not.exist')
    cy.contains(taskName).should('be.visible')
    cy.contains('Automated UI test task description').should('be.visible')
  })
})
