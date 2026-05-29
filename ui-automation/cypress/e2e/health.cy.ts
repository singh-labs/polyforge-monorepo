describe('App Health', () => {
  it('should load the homepage', () => {
    cy.visit('/')
    cy.contains('Polyforge Control Panel').should('be.visible')
  })
})
