package ap214

import "github.com/lestrrat-3d/step"

// ApplicationContext names the application for product definitions.
func ApplicationContext(application string) step.Entity {
	return step.NewEntity("APPLICATION_CONTEXT", step.String(application))
}

// ApplicationProtocolDefinition identifies the AP214 protocol and its year.
func ApplicationProtocolDefinition(status string, year int64, application step.Reference) step.Entity {
	return step.NewEntity("APPLICATION_PROTOCOL_DEFINITION",
		step.String(status), step.String("automotive_design"), step.Integer(year), application,
	)
}

// ProductContext defines a discipline within an application context.
func ProductContext(name string, application step.Reference, discipline string) step.Entity {
	return step.NewEntity("PRODUCT_CONTEXT",
		step.String(name), application, step.String(discipline),
	)
}

// Product defines a product and its applicable contexts.
func Product(identifier, name, description string, contexts ...step.Reference) step.Entity {
	return step.NewEntity("PRODUCT",
		step.String(identifier), step.String(name), step.String(description), refs(contexts),
	)
}

// ProductRelatedProductCategory groups products under a category such as part.
func ProductRelatedProductCategory(name string, products ...step.Reference) step.Entity {
	return step.NewEntity("PRODUCT_RELATED_PRODUCT_CATEGORY",
		step.String(name), step.Null{}, refs(products),
	)
}

// ProductDefinitionFormation identifies a version of a product.
func ProductDefinitionFormation(identifier, description string, product step.Reference) step.Entity {
	return step.NewEntity("PRODUCT_DEFINITION_FORMATION",
		step.String(identifier), step.String(description), product,
	)
}

// ProductDefinitionContext names a product life-cycle context.
func ProductDefinitionContext(name string, application step.Reference, lifeCycle string) step.Entity {
	return step.NewEntity("PRODUCT_DEFINITION_CONTEXT",
		step.String(name), application, step.String(lifeCycle),
	)
}

// ProductDefinition joins a product formation to a definition context.
func ProductDefinition(identifier, description string, formation, context step.Reference) step.Entity {
	return step.NewEntity("PRODUCT_DEFINITION",
		step.String(identifier), step.String(description), formation, context,
	)
}

// ProductDefinitionShape describes the shape of a product definition.
func ProductDefinitionShape(name, description string, definition step.Reference) step.Entity {
	return step.NewEntity("PRODUCT_DEFINITION_SHAPE",
		step.String(name), step.String(description), definition,
	)
}
