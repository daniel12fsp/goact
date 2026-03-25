import { describe, test, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen } from '@testing-library/react';
import React from 'react';
import Bar from '../../../src/components/Bar';
import Section from '../../../src/components/Section';
import ErrorBoundary from '../../../src/components/ErrorBoundary';

describe('Bar Component', () => {
  test('should render with default props', () => {
    render(
      <Bar>
        <div>Content</div>
      </Bar>
    );
    
    const bar = screen.getByText('Content').parentElement;
    expect(bar).toBeInTheDocument();
    expect(bar).toHaveAttribute('data-monitor', 'all');
    expect(bar).toHaveAttribute('data-position', 'top');
  });

  test('should render with custom position', () => {
    render(
      <Bar position="bottom">
        <div>Content</div>
      </Bar>
    );
    
    const bar = screen.getByText('Content').parentElement;
    expect(bar).toHaveAttribute('data-position', 'bottom');
  });

  test('should render with custom height', () => {
    render(
      <Bar height={40}>
        <div>Content</div>
      </Bar>
    );
    
    const bar = screen.getByText('Content').parentElement;
    expect(bar).toHaveStyle({ height: '40px' });
  });

  test('should render with custom monitor', () => {
    render(
      <Bar monitor={1}>
        <div>Content</div>
      </Bar>
    );
    
    const bar = screen.getByText('Content').parentElement;
    expect(bar).toHaveAttribute('data-monitor', '1');
  });

  test('should render with custom className', () => {
    render(
      <Bar className="custom-class">
        <div>Content</div>
      </Bar>
    );
    
    const bar = screen.getByText('Content').parentElement;
    expect(bar).toHaveClass('custom-class');
  });

  test('should render left position with correct classes', () => {
    render(
      <Bar position="left">
        <div>Content</div>
      </Bar>
    );
    
    const bar = screen.getByText('Content').parentElement;
    expect(bar).toHaveAttribute('data-position', 'left');
  });

  test('should render right position with correct classes', () => {
    render(
      <Bar position="right">
        <div>Content</div>
      </Bar>
    );
    
    const bar = screen.getByText('Content').parentElement;
    expect(bar).toHaveAttribute('data-position', 'right');
  });
});

describe('Section Component', () => {
  test('should render left aligned', () => {
    render(
      <Section align="left">
        <span>Content</span>
      </Section>
    );
    
    const section = screen.getByText('Content').parentElement;
    expect(section).toBeInTheDocument();
    expect(section).toHaveClass('justify-start');
  });

  test('should render center aligned', () => {
    render(
      <Section align="center">
        <span>Content</span>
      </Section>
    );
    
    const section = screen.getByText('Content').parentElement;
    expect(section).toHaveClass('justify-center');
  });

  test('should render right aligned', () => {
    render(
      <Section align="right">
        <span>Content</span>
      </Section>
    );
    
    const section = screen.getByText('Content').parentElement;
    expect(section).toHaveClass('justify-end');
  });

  test('should render with custom className', () => {
    render(
      <Section align="left" className="section-custom">
        <span>Content</span>
      </Section>
    );
    
    const section = screen.getByText('Content').parentElement;
    expect(section).toHaveClass('section-custom');
  });

  test('should render children', () => {
    render(
      <Section align="left">
        <div data-testid="child">Child 1</div>
        <div data-testid="child">Child 2</div>
      </Section>
    );
    
    const children = screen.getAllByTestId('child');
    expect(children).toHaveLength(2);
  });
});

describe('ErrorBoundary Component', () => {
  const ThrowError = ({ shouldThrow }: { shouldThrow: boolean }) => {
    if (shouldThrow) {
      throw new Error('Test error');
    }
    return <div>Normal content</div>;
  };

  const consoleError = console.error;
  
  beforeEach(() => {
    console.error = vi.fn();
  });
  
  afterEach(() => {
    console.error = consoleError;
  });

  test('should render children when no error', () => {
    render(
      <ErrorBoundary>
        <div>No error content</div>
      </ErrorBoundary>
    );
    
    expect(screen.getByText('No error content')).toBeInTheDocument();
  });

  test('should render fallback on error', () => {
    render(
      <ErrorBoundary fallback={<div>Error occurred</div>}>
        <ThrowError shouldThrow={true} />
      </ErrorBoundary>
    );
    
    expect(screen.getByText('Error occurred')).toBeInTheDocument();
  });

  test('should render default error UI when no fallback', () => {
    render(
      <ErrorBoundary>
        <ThrowError shouldThrow={true} />
      </ErrorBoundary>
    );
    
    const errorElement = screen.getByText('!');
    expect(errorElement).toBeInTheDocument();
    expect(errorElement).toHaveClass('module-error');
  });

  test('should call onError callback', () => {
    const onError = vi.fn();
    
    render(
      <ErrorBoundary onError={onError}>
        <ThrowError shouldThrow={true} />
      </ErrorBoundary>
    );
    
    expect(onError).toHaveBeenCalled();
  });

  test('should stay in error state after error', () => {
    const { rerender } = render(
      <ErrorBoundary>
        <ThrowError shouldThrow={false} />
      </ErrorBoundary>
    );

    expect(screen.getByText('Normal content')).toBeInTheDocument();

    // Simulate error
    rerender(
      <ErrorBoundary>
        <ThrowError shouldThrow={true} />
      </ErrorBoundary>
    );

    expect(screen.getByText('!')).toBeInTheDocument();

    // ErrorBoundary should stay in error state (no reset mechanism)
    rerender(
      <ErrorBoundary>
        <ThrowError shouldThrow={false} />
      </ErrorBoundary>
    );

    // Still showing error state
    expect(screen.getByText('!')).toBeInTheDocument();
  });
});
