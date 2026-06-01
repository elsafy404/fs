import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

class PaginatedList<T> extends ConsumerStatefulWidget {
  final AsyncValue<List<T>> Function(WidgetRef ref) provider;
  final Widget Function(BuildContext, T) itemBuilder;
  final Future<void> Function()? onLoadMore;
  final bool hasMore;

  const PaginatedList({
    super.key,
    required this.provider,
    required this.itemBuilder,
    this.onLoadMore,
    this.hasMore = true,
  });

  @override
  ConsumerState<PaginatedList<T>> createState() => _PaginatedListState<T>();
}

class _PaginatedListState<T> extends ConsumerState<PaginatedList<T>> {
  final _scrollController = ScrollController();
  bool _loadingMore = false;

  @override
  void initState() {
    super.initState();
    _scrollController.addListener(_onScroll);
  }

  void _onScroll() {
    if (_scrollController.position.pixels >=
            _scrollController.position.maxScrollExtent - 200 &&
        widget.hasMore &&
        !_loadingMore) {
      _loadMore();
    }
  }

  Future<void> _loadMore() async {
    if (widget.onLoadMore == null) return;
    setState(() => _loadingMore = true);
    await widget.onLoadMore!();
    setState(() => _loadingMore = false);
  }

  @override
  void dispose() {
    _scrollController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final asyncItems = widget.provider(ref);
    return asyncItems.when(
      loading: () => const Center(child: CircularProgressIndicator()),
      error: (e, _) => Center(child: Text('$e')),
      data: (items) => ListView.builder(
        controller: _scrollController,
        itemCount: items.length + (widget.hasMore ? 1 : 0),
        itemBuilder: (ctx, i) {
          if (i >= items.length) {
            return _loadingMore
                ? const Padding(
                    padding: EdgeInsets.all(16),
                    child: Center(child: CircularProgressIndicator()),
                  )
                : const SizedBox.shrink();
          }
          return widget.itemBuilder(ctx, items[i]);
        },
      ),
    );
  }
}
